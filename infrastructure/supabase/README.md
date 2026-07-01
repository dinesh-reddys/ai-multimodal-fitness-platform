# Supabase

Apply migrations with the Supabase CLI:

```bash
supabase link --project-ref replace-me
supabase db push
```

The backend uses the service role key for `analysis_cache`, `clarification_sessions`, and payment event writes. Do not ship that key in the Flutter app.
