package payments

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/config"
)

var ErrInvalidSignature = errors.New("invalid stripe signature")

type StripeWebhookHandler struct {
	secret string
}

func NewStripeWebhookHandler(cfg config.Config) *StripeWebhookHandler {
	return &StripeWebhookHandler{secret: cfg.StripeWebhookSecret}
}

func (h *StripeWebhookHandler) Handle(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, req.Body, 1<<20))
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	if h.secret != "" {
		if err := VerifyStripeSignature(body, req.Header.Get("Stripe-Signature"), h.secret, 5*time.Minute); err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
	}

	var event struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	}
	if err := json.Unmarshal(body, &event); err != nil {
		http.Error(w, "invalid stripe event", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"received": true,
		"id":       event.ID,
		"type":     event.Type,
	})
}

func VerifyStripeSignature(payload []byte, signatureHeader, secret string, tolerance time.Duration) error {
	timestamp, signature, err := parseStripeSignature(signatureHeader)
	if err != nil {
		return err
	}
	if time.Since(time.Unix(timestamp, 0)) > tolerance {
		return ErrInvalidSignature
	}

	signedPayload := fmt.Sprintf("%d.%s", timestamp, string(payload))
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signedPayload))
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(signature)) {
		return ErrInvalidSignature
	}
	return nil
}

func parseStripeSignature(header string) (int64, string, error) {
	if header == "" {
		return 0, "", ErrInvalidSignature
	}
	parts := strings.Split(header, ",")
	var timestamp int64
	var signature string
	for _, part := range parts {
		keyValue := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(keyValue) != 2 {
			continue
		}
		switch keyValue[0] {
		case "t":
			parsed, err := strconv.ParseInt(keyValue[1], 10, 64)
			if err != nil {
				return 0, "", ErrInvalidSignature
			}
			timestamp = parsed
		case "v1":
			signature = keyValue[1]
		}
	}
	if timestamp == 0 || signature == "" {
		return 0, "", ErrInvalidSignature
	}
	return timestamp, signature, nil
}
