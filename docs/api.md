# API Reference

Base URL in local development:

```text
http://localhost:8080
```

## Health

```http
GET /healthz
```

Returns:

```json
{ "ok": true, "service": "fitai-api" }
```

## Analyze Food

```http
POST /v1/analyze/food
Content-Type: application/json
```

```json
{
  "image_base64": "data:image/jpeg;base64,...",
  "locale": "en-US",
  "user_profile": {
    "goal": "fat_loss",
    "height_cm": 178,
    "weight_kg": 74,
    "dietary_preferences": ["high_protein"]
  }
}
```

## Analyze Equipment

```http
POST /v1/analyze/equipment
Content-Type: application/json
```

```json
{
  "image_base64": "data:image/jpeg;base64,...",
  "locale": "en-US",
  "user_profile": {
    "goal": "strength",
    "experience_level": "intermediate"
  }
}
```

## Continue Clarification

```http
POST /v1/clarifications/{session_id}
Content-Type: application/json
```

```json
{
  "answers": {
    "portion_size": "one medium bowl",
    "cooking_method": "grilled"
  }
}
```

## Result Shape

```json
{
  "status": "complete",
  "session_id": "",
  "cache_hit": false,
  "confidence": 0.89,
  "summary": "Detected a cable machine and dumbbells.",
  "items": [
    {
      "name": "adjustable dumbbell",
      "category": "equipment",
      "confidence": 0.93,
      "metadata": {
        "recommended_exercises": ["goblet squat", "single-arm row"]
      }
    }
  ],
  "workout_plan": {
    "title": "Upper Body Strength",
    "days_per_week": 4,
    "blocks": []
  },
  "clarifying_questions": []
}
```
