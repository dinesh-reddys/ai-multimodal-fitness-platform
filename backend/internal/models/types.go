package models

import "time"

type AnalysisType string

const (
	AnalysisTypeFood      AnalysisType = "food"
	AnalysisTypeEquipment AnalysisType = "equipment"

	StatusComplete           = "complete"
	StatusNeedsClarification = "needs_clarification"
)

type AnalyzeRequest struct {
	ImageBase64          string         `json:"image_base64"`
	Locale               string         `json:"locale,omitempty"`
	UserProfile          UserProfile    `json:"user_profile,omitempty"`
	ClarificationAnswers map[string]any `json:"clarification_answers,omitempty"`
	ClientTraceID        string         `json:"client_trace_id,omitempty"`
}

type ClarificationRequest struct {
	Answers map[string]any `json:"answers"`
}

type UserProfile struct {
	Goal                string         `json:"goal,omitempty"`
	ExperienceLevel     string         `json:"experience_level,omitempty"`
	HeightCM            float64        `json:"height_cm,omitempty"`
	WeightKG            float64        `json:"weight_kg,omitempty"`
	Age                 int            `json:"age,omitempty"`
	DietaryPreferences  []string       `json:"dietary_preferences,omitempty"`
	EquipmentAvailable  []string       `json:"equipment_available,omitempty"`
	Injuries            []string       `json:"injuries,omitempty"`
	TrainingDaysPerWeek int            `json:"training_days_per_week,omitempty"`
	Extra               map[string]any `json:"extra,omitempty"`
}

type AnalysisResult struct {
	Status               string                `json:"status"`
	SessionID            string                `json:"session_id,omitempty"`
	CacheHit             bool                  `json:"cache_hit"`
	Confidence           float64               `json:"confidence"`
	Summary              string                `json:"summary"`
	Items                []AnalyzedItem        `json:"items"`
	Nutrition            *NutritionEstimate    `json:"nutrition,omitempty"`
	WorkoutPlan          *WorkoutPlan          `json:"workout_plan,omitempty"`
	ClarifyingQuestions  []ClarifyingQuestion  `json:"clarifying_questions"`
	SafetyNotes          []string              `json:"safety_notes,omitempty"`
	ProviderDiagnostics  ProviderDiagnostics   `json:"provider_diagnostics,omitempty"`
	GeneratedAt          time.Time             `json:"generated_at"`
}

type ProviderDiagnostics struct {
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
	Offline  bool   `json:"offline,omitempty"`
}

type AnalyzedItem struct {
	Name       string         `json:"name"`
	Category   string         `json:"category"`
	Confidence float64        `json:"confidence"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

type NutritionEstimate struct {
	CaloriesKCal float64          `json:"calories_kcal"`
	ProteinG     float64          `json:"protein_g"`
	CarbsG       float64          `json:"carbs_g"`
	FatG         float64          `json:"fat_g"`
	Portion      string           `json:"portion,omitempty"`
	Ingredients  []AnalyzedItem   `json:"ingredients,omitempty"`
	Metadata     map[string]any   `json:"metadata,omitempty"`
}

type WorkoutPlan struct {
	Title       string         `json:"title"`
	DaysPerWeek int            `json:"days_per_week"`
	Blocks      []WorkoutBlock `json:"blocks"`
}

type WorkoutBlock struct {
	Name      string     `json:"name"`
	Focus     string     `json:"focus"`
	Exercises []Exercise `json:"exercises"`
}

type Exercise struct {
	Name        string   `json:"name"`
	Sets        int      `json:"sets"`
	Reps        string   `json:"reps"`
	RestSeconds int      `json:"rest_seconds"`
	Cues        []string `json:"cues,omitempty"`
}

type ClarifyingQuestion struct {
	ID      string   `json:"id"`
	Prompt  string   `json:"prompt"`
	Type    string   `json:"type"`
	Options []string `json:"options,omitempty"`
}

type ClarificationSession struct {
	ID           string         `json:"id"`
	AnalysisType AnalysisType   `json:"analysis_type"`
	Request      AnalyzeRequest `json:"request"`
	Questions    []ClarifyingQuestion `json:"questions"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	CompletedAt  *time.Time     `json:"completed_at,omitempty"`
}
