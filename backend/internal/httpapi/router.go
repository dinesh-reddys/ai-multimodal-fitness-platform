package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/analysis"
	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/config"
	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/models"
	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/payments"
)

type Router struct {
	cfg      config.Config
	analysis *analysis.Service
	stripe   *payments.StripeWebhookHandler
}

func NewRouter(cfg config.Config, analysisService *analysis.Service, stripe *payments.StripeWebhookHandler) http.Handler {
	router := &Router{
		cfg:      cfg,
		analysis: analysisService,
		stripe:   stripe,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", router.health)
	mux.HandleFunc("/v1/analyze/food", router.analyzeFood)
	mux.HandleFunc("/v1/analyze/equipment", router.analyzeEquipment)
	mux.HandleFunc("/v1/clarifications/", router.continueClarification)
	mux.HandleFunc("/v1/payments/stripe/webhook", router.stripe.Handle)
	return cors(logging(mux))
}

func (r *Router) health(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"service": "fitai-api",
		"env":     r.cfg.AppEnv,
	})
}

func (r *Router) analyzeFood(w http.ResponseWriter, req *http.Request) {
	r.handleAnalyze(w, req, models.AnalysisTypeFood)
}

func (r *Router) analyzeEquipment(w http.ResponseWriter, req *http.Request) {
	r.handleAnalyze(w, req, models.AnalysisTypeEquipment)
}

func (r *Router) handleAnalyze(w http.ResponseWriter, req *http.Request, analysisType models.AnalysisType) {
	if req.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var payload models.AnalyzeRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}

	result, err := r.analysis.Analyze(req.Context(), analysisType, payload)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (r *Router) continueClarification(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	sessionID := strings.TrimPrefix(req.URL.Path, "/v1/clarifications/")
	if sessionID == "" || strings.Contains(sessionID, "/") {
		writeError(w, http.StatusBadRequest, "valid session id is required")
		return
	}

	var payload models.ClarificationRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}

	result, err := r.analysis.ContinueClarification(req.Context(), sessionID, payload)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, analysis.ErrImageRequired),
		errors.Is(err, analysis.ErrInvalidImage),
		errors.Is(err, analysis.ErrAnswersRequired):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, analysis.ErrImageTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, err.Error())
	case errors.Is(err, analysis.ErrSessionNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{
		"error": message,
	})
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, req)
		log.Printf("%s %s %s", req.Method, req.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if req.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, req)
	})
}
