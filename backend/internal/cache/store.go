package cache

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/config"
	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/models"
)

type Store struct {
	mu      sync.RWMutex
	memory  map[string]models.AnalysisResult
	baseURL string
	apiKey  string
	http    *http.Client
}

func NewStore(cfg config.Config) *Store {
	return &Store{
		memory:  make(map[string]models.AnalysisResult),
		baseURL: strings.TrimRight(cfg.SupabaseURL, "/"),
		apiKey:  cfg.SupabaseServiceRoleKey,
		http: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *Store) GetAnalysis(ctx context.Context, key string) (models.AnalysisResult, bool, error) {
	s.mu.RLock()
	result, ok := s.memory[key]
	s.mu.RUnlock()
	if ok {
		return result, true, nil
	}

	if !s.hasSupabase() {
		return models.AnalysisResult{}, false, nil
	}

	endpoint := fmt.Sprintf("%s/rest/v1/analysis_cache?cache_key=eq.%s&select=payload", s.baseURL, url.QueryEscape(key))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return models.AnalysisResult{}, false, err
	}
	s.addSupabaseHeaders(req)

	resp, err := s.http.Do(req)
	if err != nil {
		return models.AnalysisResult{}, false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return models.AnalysisResult{}, false, fmt.Errorf("supabase cache get failed with status %d", resp.StatusCode)
	}

	var rows []struct {
		Payload models.AnalysisResult `json:"payload"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return models.AnalysisResult{}, false, err
	}
	if len(rows) == 0 {
		return models.AnalysisResult{}, false, nil
	}

	s.mu.Lock()
	s.memory[key] = rows[0].Payload
	s.mu.Unlock()
	return rows[0].Payload, true, nil
}

func (s *Store) SetAnalysis(ctx context.Context, key string, result models.AnalysisResult) error {
	s.mu.Lock()
	s.memory[key] = result
	s.mu.Unlock()

	if !s.hasSupabase() {
		return nil
	}

	body := map[string]any{
		"cache_key":  key,
		"payload":    result,
		"expires_at": time.Now().UTC().Add(30 * 24 * time.Hour),
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return err
	}

	endpoint := s.baseURL + "/rest/v1/analysis_cache?on_conflict=cache_key"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(encoded))
	if err != nil {
		return err
	}
	s.addSupabaseHeaders(req)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "resolution=merge-duplicates")

	resp, err := s.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("supabase cache set failed with status %d", resp.StatusCode)
	}
	return nil
}

func (s *Store) hasSupabase() bool {
	return s.baseURL != "" && s.apiKey != ""
}

func (s *Store) addSupabaseHeaders(req *http.Request) {
	req.Header.Set("apikey", s.apiKey)
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
}
