package analysis

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/models"
)

var (
	ErrImageRequired    = errors.New("image_base64 is required")
	ErrImageTooLarge    = errors.New("image payload exceeds maximum allowed size")
	ErrInvalidImage     = errors.New("image_base64 is not valid base64")
	ErrSessionNotFound  = errors.New("clarification session was not found")
	ErrAnswersRequired  = errors.New("clarification answers are required")
)

type Cache interface {
	GetAnalysis(ctx context.Context, key string) (models.AnalysisResult, bool, error)
	SetAnalysis(ctx context.Context, key string, result models.AnalysisResult) error
}

type LLM interface {
	Analyze(ctx context.Context, analysisType models.AnalysisType, request models.AnalyzeRequest) (models.AnalysisResult, error)
}

type Options struct {
	Cache         Cache
	LLM           LLM
	MaxImageBytes int64
}

type Service struct {
	cache         Cache
	llm           LLM
	maxImageBytes int64

	sessionsMu sync.RWMutex
	sessions   map[string]models.ClarificationSession
}

func NewService(opts Options) *Service {
	if opts.MaxImageBytes == 0 {
		opts.MaxImageBytes = 7 * 1024 * 1024
	}
	return &Service{
		cache:         opts.Cache,
		llm:           opts.LLM,
		maxImageBytes: opts.MaxImageBytes,
		sessions:      make(map[string]models.ClarificationSession),
	}
}

func (s *Service) Analyze(ctx context.Context, analysisType models.AnalysisType, req models.AnalyzeRequest) (models.AnalysisResult, error) {
	normalizedImage, err := s.normalizeImage(req.ImageBase64)
	if err != nil {
		return models.AnalysisResult{}, err
	}
	req.ImageBase64 = normalizedImage

	cacheKey, err := cacheKeyFor(analysisType, req)
	if err != nil {
		return models.AnalysisResult{}, err
	}

	if s.cache != nil {
		if cached, ok, err := s.cache.GetAnalysis(ctx, cacheKey); err == nil && ok {
			cached.CacheHit = true
			return cached, nil
		}
	}

	result, err := s.llm.Analyze(ctx, analysisType, req)
	if err != nil {
		return models.AnalysisResult{}, err
	}
	result = normalizeResult(result)

	if result.Status == models.StatusNeedsClarification {
		session := s.createSession(analysisType, req, result.ClarifyingQuestions)
		result.SessionID = session.ID
		return result, nil
	}

	if s.cache != nil {
		_ = s.cache.SetAnalysis(ctx, cacheKey, result)
	}
	return result, nil
}

func (s *Service) ContinueClarification(ctx context.Context, sessionID string, req models.ClarificationRequest) (models.AnalysisResult, error) {
	if len(req.Answers) == 0 {
		return models.AnalysisResult{}, ErrAnswersRequired
	}

	session, ok := s.getSession(sessionID)
	if !ok {
		return models.AnalysisResult{}, ErrSessionNotFound
	}
	session.Request.ClarificationAnswers = req.Answers

	cacheKey, err := cacheKeyFor(session.AnalysisType, session.Request)
	if err != nil {
		return models.AnalysisResult{}, err
	}

	if s.cache != nil {
		if cached, ok, err := s.cache.GetAnalysis(ctx, cacheKey); err == nil && ok {
			cached.CacheHit = true
			cached.SessionID = sessionID
			s.completeSession(sessionID)
			return cached, nil
		}
	}

	result, err := s.llm.Analyze(ctx, session.AnalysisType, session.Request)
	if err != nil {
		return models.AnalysisResult{}, err
	}
	result = normalizeResult(result)
	result.SessionID = sessionID

	if result.Status == models.StatusNeedsClarification {
		s.updateSessionQuestions(sessionID, result.ClarifyingQuestions)
		return result, nil
	}

	s.completeSession(sessionID)
	if s.cache != nil {
		_ = s.cache.SetAnalysis(ctx, cacheKey, result)
	}
	return result, nil
}

func (s *Service) normalizeImage(value string) (string, error) {
	if strings.TrimSpace(value) == "" {
		return "", ErrImageRequired
	}
	if comma := strings.Index(value, ","); comma >= 0 && strings.Contains(value[:comma], "base64") {
		value = value[comma+1:]
	}
	value = strings.TrimSpace(value)

	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(value)
		if err != nil {
			return "", ErrInvalidImage
		}
	}
	if int64(len(decoded)) > s.maxImageBytes {
		return "", ErrImageTooLarge
	}
	return base64.StdEncoding.EncodeToString(decoded), nil
}

func cacheKeyFor(analysisType models.AnalysisType, req models.AnalyzeRequest) (string, error) {
	payload := struct {
		AnalysisType models.AnalysisType `json:"analysis_type"`
		ImageBase64   string              `json:"image_base64"`
		Locale        string              `json:"locale,omitempty"`
		UserProfile   models.UserProfile  `json:"user_profile,omitempty"`
		Answers       map[string]any      `json:"answers,omitempty"`
	}{
		AnalysisType: analysisType,
		ImageBase64:   req.ImageBase64,
		Locale:        req.Locale,
		UserProfile:   req.UserProfile,
		Answers:       req.ClarificationAnswers,
	}
	bytes, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(bytes)
	return hex.EncodeToString(sum[:]), nil
}

func normalizeResult(result models.AnalysisResult) models.AnalysisResult {
	if result.Status == "" {
		result.Status = models.StatusComplete
	}
	if result.GeneratedAt.IsZero() {
		result.GeneratedAt = time.Now().UTC()
	}
	if result.ClarifyingQuestions == nil {
		result.ClarifyingQuestions = []models.ClarifyingQuestion{}
	}
	if result.Items == nil {
		result.Items = []models.AnalyzedItem{}
	}
	return result
}

func (s *Service) createSession(analysisType models.AnalysisType, req models.AnalyzeRequest, questions []models.ClarifyingQuestion) models.ClarificationSession {
	now := time.Now().UTC()
	session := models.ClarificationSession{
		ID:           "cr_" + randomHex(12),
		AnalysisType: analysisType,
		Request:      req,
		Questions:    questions,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	s.sessionsMu.Lock()
	defer s.sessionsMu.Unlock()
	s.sessions[session.ID] = session
	return session
}

func (s *Service) getSession(id string) (models.ClarificationSession, bool) {
	s.sessionsMu.RLock()
	defer s.sessionsMu.RUnlock()
	session, ok := s.sessions[id]
	return session, ok
}

func (s *Service) updateSessionQuestions(id string, questions []models.ClarifyingQuestion) {
	s.sessionsMu.Lock()
	defer s.sessionsMu.Unlock()
	session, ok := s.sessions[id]
	if !ok {
		return
	}
	session.Questions = questions
	session.UpdatedAt = time.Now().UTC()
	s.sessions[id] = session
}

func (s *Service) completeSession(id string) {
	s.sessionsMu.Lock()
	defer s.sessionsMu.Unlock()
	session, ok := s.sessions[id]
	if !ok {
		return
	}
	now := time.Now().UTC()
	session.CompletedAt = &now
	session.UpdatedAt = now
	s.sessions[id] = session
}

func randomHex(size int) string {
	bytes := make([]byte, size)
	if _, err := rand.Read(bytes); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}
