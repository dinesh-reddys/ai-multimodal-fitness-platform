# Resume Proof Notes

This repository intentionally maps to the public project description.

## Flutter and WebAssembly

- `apps/mobile` contains the Flutter client shell.
- `packages/pose-wasm` contains an AssemblyScript module for pose interpolation and rep cadence scoring.
- `packages/webgl-exercise-engine` contains a WebGL renderer that can be embedded on Flutter Web through `HtmlElementView`.

## Go Backend

- `backend/cmd/api` starts the service.
- `backend/internal/httpapi` exposes REST routes.
- `backend/internal/analysis` implements the image analysis and clarification workflow.
- `backend/internal/llm` owns the OpenAI-compatible API client.

## Supabase and Cost Control

- `infrastructure/supabase/migrations/001_initial.sql` defines cache and session tables.
- `backend/internal/cache` checks Supabase before LLM calls.
- Cache keys are derived from normalized image bytes and request context to avoid redundant multimodal calls.

## Payments

- `backend/internal/payments` separates Stripe webhook verification from Apple/Google IAP receipt verification.
- `infrastructure/payments/stripe-webhooks.md` documents required events.
