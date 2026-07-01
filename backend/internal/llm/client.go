package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/config"
	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/models"
)

type Client struct {
	baseURL string
	apiKey  string
	model   string
	http    *http.Client
}

func NewClient(cfg config.Config) *Client {
	return &Client{
		baseURL: strings.TrimRight(cfg.LLMAPIBase, "/"),
		apiKey:  cfg.LLMAPIKey,
		model:   cfg.LLMModel,
		http: &http.Client{
			Timeout: 35 * time.Second,
		},
	}
}

func (c *Client) Analyze(ctx context.Context, analysisType models.AnalysisType, request models.AnalyzeRequest) (models.AnalysisResult, error) {
	if c.apiKey == "" || c.model == "" {
		return offlineResult(analysisType, request), nil
	}

	body := chatCompletionRequest{
		Model: c.model,
		Messages: []chatMessage{
			{
				Role: "system",
				Content: []contentPart{{
					Type: "text",
					Text: systemPrompt(analysisType),
				}},
			},
			{
				Role: "user",
				Content: []contentPart{
					{Type: "text", Text: userPrompt(request)},
					{Type: "image_url", ImageURL: &imageURL{URL: "data:image/jpeg;base64," + request.ImageBase64}},
				},
			},
		},
		Temperature: 0.2,
		ResponseFormat: map[string]string{
			"type": "json_object",
		},
	}

	encoded, err := json.Marshal(body)
	if err != nil {
		return models.AnalysisResult{}, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(encoded))
	if err != nil {
		return models.AnalysisResult{}, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return models.AnalysisResult{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return models.AnalysisResult{}, fmt.Errorf("llm request failed with status %d", resp.StatusCode)
	}

	var parsed chatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return models.AnalysisResult{}, err
	}
	if len(parsed.Choices) == 0 {
		return models.AnalysisResult{}, errors.New("llm response did not include choices")
	}

	var result models.AnalysisResult
	if err := json.Unmarshal([]byte(parsed.Choices[0].Message.Content), &result); err != nil {
		return models.AnalysisResult{}, fmt.Errorf("llm returned invalid JSON: %w", err)
	}
	result.ProviderDiagnostics.Provider = "openai-compatible"
	result.ProviderDiagnostics.Model = c.model
	return result, nil
}

type chatCompletionRequest struct {
	Model          string            `json:"model"`
	Messages       []chatMessage     `json:"messages"`
	Temperature    float64           `json:"temperature"`
	ResponseFormat map[string]string `json:"response_format"`
}

type chatMessage struct {
	Role    string        `json:"role"`
	Content []contentPart `json:"content"`
}

type contentPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *imageURL `json:"image_url,omitempty"`
}

type imageURL struct {
	URL string `json:"url"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func systemPrompt(analysisType models.AnalysisType) string {
	base := "You are a careful fitness analysis engine. Return only JSON matching the backend models. Use status complete or needs_clarification. Never invent medical certainty. Include safety_notes when relevant."
	switch analysisType {
	case models.AnalysisTypeFood:
		return base + " Estimate visible foods, portion assumptions, calories, protein, carbs, and fat. Ask concise clarification questions when portion size or cooking method is ambiguous."
	case models.AnalysisTypeEquipment:
		return base + " Identify gym equipment, possible exercises, setup cues, and a personalized workout plan from the user's profile. Ask clarification questions when equipment identity or user constraints are ambiguous."
	default:
		return base
	}
}

func userPrompt(request models.AnalyzeRequest) string {
	profile, _ := json.Marshal(request.UserProfile)
	answers, _ := json.Marshal(request.ClarificationAnswers)
	return fmt.Sprintf("Locale: %s\nUser profile: %s\nClarification answers: %s", request.Locale, string(profile), string(answers))
}

func offlineResult(analysisType models.AnalysisType, request models.AnalyzeRequest) models.AnalysisResult {
	result := models.AnalysisResult{
		Status:      models.StatusNeedsClarification,
		Confidence: 0.62,
		Summary:    "Offline development mode produced a structured placeholder because LLM_API_KEY or LLM_MODEL is not configured.",
		ProviderDiagnostics: models.ProviderDiagnostics{
			Provider: "offline-stub",
			Offline:  true,
		},
		GeneratedAt: time.Now().UTC(),
	}

	if len(request.ClarificationAnswers) > 0 {
		result.Status = models.StatusComplete
		result.Confidence = 0.78
	}

	switch analysisType {
	case models.AnalysisTypeFood:
		result.Items = []models.AnalyzedItem{{
			Name:       "meal item",
			Category:   "food",
			Confidence: result.Confidence,
			Metadata: map[string]any{
				"source": "offline_stub",
			},
		}}
		result.Nutrition = &models.NutritionEstimate{
			CaloriesKCal: 420,
			ProteinG:     28,
			CarbsG:       42,
			FatG:         14,
			Portion:      "estimated from image",
		}
		result.ClarifyingQuestions = []models.ClarifyingQuestion{
			{ID: "portion_size", Prompt: "What portion size best describes this meal?", Type: "text"},
			{ID: "cooking_method", Prompt: "Was the main item fried, grilled, baked, or raw?", Type: "single_choice", Options: []string{"grilled", "fried", "baked", "raw"}},
		}
	case models.AnalysisTypeEquipment:
		result.Items = []models.AnalyzedItem{{
			Name:       "strength equipment",
			Category:   "equipment",
			Confidence: result.Confidence,
			Metadata: map[string]any{
				"recommended_exercises": []string{"goblet squat", "single-arm row", "press"},
			},
		}}
		result.WorkoutPlan = &models.WorkoutPlan{
			Title:       "Equipment-Based Strength Session",
			DaysPerWeek: 3,
			Blocks: []models.WorkoutBlock{{
				Name:  "Full Body",
				Focus: "strength",
				Exercises: []models.Exercise{
					{Name: "Goblet squat", Sets: 3, Reps: "8-12", RestSeconds: 90, Cues: []string{"Brace before descending", "Keep knees tracking over toes"}},
					{Name: "Single-arm row", Sets: 3, Reps: "10 each side", RestSeconds: 75, Cues: []string{"Pull elbow toward hip"}},
				},
			}},
		}
		result.ClarifyingQuestions = []models.ClarifyingQuestion{
			{ID: "equipment_weight", Prompt: "Do you know the available weight range?", Type: "text"},
			{ID: "training_goal", Prompt: "Is the priority strength, hypertrophy, fat loss, or mobility?", Type: "single_choice", Options: []string{"strength", "hypertrophy", "fat_loss", "mobility"}},
		}
	}

	if result.Status == models.StatusComplete {
		result.ClarifyingQuestions = []models.ClarifyingQuestion{}
	}
	return result
}
