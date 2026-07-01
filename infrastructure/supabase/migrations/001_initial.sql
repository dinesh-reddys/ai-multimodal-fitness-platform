create extension if not exists "pgcrypto";

create table if not exists public.user_profiles (
  id uuid primary key references auth.users(id) on delete cascade,
  goal text,
  experience_level text,
  height_cm numeric,
  weight_kg numeric,
  dietary_preferences text[] default '{}',
  equipment_available text[] default '{}',
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists public.analysis_cache (
  cache_key text primary key,
  payload jsonb not null,
  expires_at timestamptz not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create index if not exists analysis_cache_expires_at_idx
  on public.analysis_cache (expires_at);

create table if not exists public.clarification_sessions (
  id text primary key,
  user_id uuid references auth.users(id) on delete set null,
  analysis_type text not null check (analysis_type in ('food', 'equipment')),
  request_payload jsonb not null,
  questions jsonb not null default '[]'::jsonb,
  completed_at timestamptz,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists public.subscription_events (
  id uuid primary key default gen_random_uuid(),
  provider text not null,
  provider_event_id text not null,
  event_type text not null,
  user_id uuid references auth.users(id) on delete set null,
  payload jsonb not null,
  received_at timestamptz not null default now(),
  unique (provider, provider_event_id)
);

alter table public.user_profiles enable row level security;
alter table public.analysis_cache enable row level security;
alter table public.clarification_sessions enable row level security;
alter table public.subscription_events enable row level security;

create policy "profiles are readable by owner"
  on public.user_profiles
  for select
  using (auth.uid() = id);

create policy "profiles are writable by owner"
  on public.user_profiles
  for all
  using (auth.uid() = id)
  with check (auth.uid() = id);

create policy "service role manages cache"
  on public.analysis_cache
  for all
  using (auth.role() = 'service_role')
  with check (auth.role() = 'service_role');

create policy "service role manages clarification sessions"
  on public.clarification_sessions
  for all
  using (auth.role() = 'service_role')
  with check (auth.role() = 'service_role');

create policy "service role manages subscription events"
  on public.subscription_events
  for all
  using (auth.role() = 'service_role')
  with check (auth.role() = 'service_role');
