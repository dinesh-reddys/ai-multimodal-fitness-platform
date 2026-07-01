# AI Multimodal Fitness Platform

A cross-platform fitness product scaffold with a Go REST API, Flutter client, Supabase persistence, multimodal LLM analysis, WebAssembly-assisted pose math, and a WebGL exercise animation engine.

This repository is built to support the project described on the resume:

- Cross-platform iOS, Android, and web app using Flutter.
- WebAssembly and WebGL package for interactive exercise animations targeting 120 Hz displays.
- Go backend that accepts Base64 image payloads, runs gym equipment and food analysis, and manages stateful clarification loops.
- Supabase-backed auth/cache tables to deduplicate expensive LLM requests.
- Stripe webhook and Apple/Google IAP integration boundaries.

## Repository Layout

```text
.
├── apps/mobile                         # Flutter app shell
├── backend                             # Go REST API
├── docs                                # Architecture, API, and resume proof notes
├── infrastructure
│   ├── payments                        # Payment webhook contract notes
│   └── supabase/migrations             # Auth-adjacent profile/cache/session schema
├── packages
│   ├── pose-wasm                       # AssemblyScript Wasm module for pose math
│   └── webgl-exercise-engine           # TypeScript WebGL renderer
└── scripts                             # Local development helpers
```

## Quick Start

Copy the environment file:

```bash
cp .env.example .env
```

Run the API after installing Go:

```bash
cd backend
go run ./cmd/api
```

Run the Flutter app after installing Flutter:

```bash
cd apps/mobile
flutter pub get
flutter run --dart-define=API_BASE_URL=http://localhost:8080
```

Build the WebGL and Wasm packages after installing Node.js:

```bash
cd packages/pose-wasm && npm install && npm run build
cd ../webgl-exercise-engine && npm install && npm run build
```

## Core API Flow

1. The client sends a Base64 image to `/v1/analyze/food` or `/v1/analyze/equipment`.
2. The backend normalizes and hashes the image plus context.
3. Supabase cache is checked before any LLM call.
4. The LLM returns strict JSON for detected objects, calories, confidence, and follow-up questions.
5. If confidence is low, the backend stores a clarification session.
6. Client submits answers to `/v1/clarifications/{session_id}`.
7. Backend completes the structured result and caches it for repeated queries.

## Current Status

This is a production-shaped starter repository. It intentionally avoids committing real API keys, Supabase project IDs, Apple/Google credentials, or Stripe secrets. Go and Flutter were not installed on the creation machine, so the code is scaffolded and formatted by hand, with CI configured to validate it in an environment that has the required SDKs.
