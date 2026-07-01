package analysis

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/models"
)

func TestAnalyzeRejectsInvalidBase64(t *testing.T) {
	service := NewService(Options{LLM: fakeLLM{}})

	_, err := service.Analyze(context.Background(), models.AnalysisTypeFood, models.AnalyzeRequest{
		ImageBase64: "not-valid-base64",
	})

	if !errors.Is(err, ErrInvalidImage) {
		t.Fatalf("expected ErrInvalidImage, got %v", err)
	}
}

func TestClarificationRoundTrip(t *testing.T) {
	service := NewService(Options{LLM: fakeLLM{}})
	image := base64.StdEncoding.EncodeToString([]byte("tiny-image"))

	first, err := service.Analyze(context.Background(), models.AnalysisTypeEquipment, models.AnalyzeRequest{
		ImageBase64: image,
	})
	if err != nil {
		t.Fatalf("analyze failed: %v", err)
	}
	if first.Status != models.StatusNeedsClarification {
		t.Fatalf("expected clarification status, got %s", first.Status)
	}
	if first.SessionID == "" {
		t.Fatal("expected session id")
	}

	second, err := service.ContinueClarification(context.Background(), first.SessionID, models.ClarificationRequest{
		Answers: map[string]any{"training_goal": "strength"},
	})
	if err != nil {
		t.Fatalf("continue failed: %v", err)
	}
	if second.Status != models.StatusComplete {
		t.Fatalf("expected complete status, got %s", second.Status)
	}
}

type fakeLLM struct{}

func (fakeLLM) Analyze(ctx context.Context, analysisType models.AnalysisType, request models.AnalyzeRequest) (models.AnalysisResult, error) {
	_ = ctx
	_ = analysisType
	if len(request.ClarificationAnswers) == 0 {
		return models.AnalysisResult{
			Status:     models.StatusNeedsClarification,
			Confidence: 0.4,
			Summary:   "Need more information.",
			ClarifyingQuestions: []models.ClarifyingQuestion{{
				ID:     "training_goal",
				Prompt: "What is your training goal?",
				Type:   "text",
			}},
		}, nil
	}
	return models.AnalysisResult{
		Status:     models.StatusComplete,
		Confidence: 0.9,
		Summary:   "Completed.",
	}, nil
}
