# Architecture

## System Overview

```text
Flutter app
  |-- image picker, auth state, workout plan UI
  |-- WebGL canvas on web through HtmlElementView
  |-- native fallback animation state on iOS/Android
        |
        v
Go REST API
  |-- Base64 validation and hash-based deduplication
  |-- multimodal LLM client
  |-- clarification session state machine
  |-- payment webhook verification boundary
        |
        v
Supabase
  |-- user_profiles
  |-- analysis_cache
  |-- clarification_sessions
  |-- subscription_events
```

## Why This Shape

The backend owns expensive and sensitive work: LLM calls, cache writes, payment webhook verification, and service-role Supabase access. The Flutter app only needs the public API URL and Supabase anonymous key for auth.

Image analysis is modeled as a two-step workflow because food and equipment recognition often need clarification. Instead of returning weak guesses, the API can return a `needs_clarification` status with short questions. Once the user answers, the same session is completed and cached.

## Performance Notes

- Base64 payloads are size checked before decoding.
- Cache keys include analysis type, user context, and normalized image bytes.
- LLM calls are skipped when Supabase returns a cache hit.
- WebGL rendering runs in the browser animation loop and is separated from Flutter widget rebuilds.
- Pose interpolation and rep cadence math live in the Wasm package so heavier browser math can be moved out of Dart.

## Security Boundaries

- Service role keys stay in the backend only.
- Client apps call backend endpoints, not LLM endpoints directly.
- Stripe webhook verification is isolated under `internal/payments`.
- Apple and Google IAP receipt validation are represented as provider interfaces so they can be completed without changing API handlers.
