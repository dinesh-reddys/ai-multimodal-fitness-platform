# FitAI API

Go REST API for multimodal image analysis, clarification sessions, Supabase cache access, and payment webhooks.

Run:

```bash
go run ./cmd/api
```

Example health check:

```bash
curl http://localhost:8080/healthz
```

The API runs in offline stub mode when `LLM_API_KEY` or `LLM_MODEL` is empty. This keeps the Flutter app usable during local development while still preserving the production LLM integration boundary.
