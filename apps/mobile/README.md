# FitAI Mobile

Flutter client for the AI Multimodal Fitness Platform.

Run locally:

```bash
flutter pub get
flutter run --dart-define=API_BASE_URL=http://localhost:8080
```

For Supabase auth, pass the public values at build time:

```bash
flutter run \
  --dart-define=API_BASE_URL=http://localhost:8080 \
  --dart-define=SUPABASE_URL=https://replace-me.supabase.co \
  --dart-define=SUPABASE_ANON_KEY=replace_me
```
