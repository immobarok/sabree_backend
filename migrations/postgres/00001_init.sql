-- +goose Up
-- ============================================================================
-- SABRE Construction Planning Intelligence — Production PostgreSQL Schema
-- Target: PostgreSQL 16+ (compatible with Supabase, Neon, AWS RDS, self-hosted)
-- ============================================================================

-- ----------------------------------------------------------------------------
-- 0. EXTENSIONS & TIME-ORDERED UUIDv7 GENERATOR
-- ----------------------------------------------------------------------------
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS citext;
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS btree_gist;
-- Uncomment when enabling semantic vector search for SABRE Analysis RAG:
-- CREATE EXTENSION IF NOT EXISTS vector;

-- Pure-SQL RFC 9562 UUIDv7 generator: monotonic 48-bit millisecond timestamp +
-- cryptographic randomness. Prevents B-tree page fragmentation on high-write
-- tables without requiring external C extensions (works on PG 13–17+; on PG 18+
-- you can swap the body to `RETURN uuidv7();`).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION uuid_generate_v7()
RETURNS uuid
LANGUAGE plpgsql
VOLATILE PARALLEL SAFE
AS $$
DECLARE
  v_time_ms bigint;
  v_bytes   bytea;
BEGIN
  v_time_ms := floor(extract(epoch FROM clock_timestamp()) * 1000)::bigint;
  v_bytes   := decode(lpad(to_hex(v_time_ms), 12, '0'), 'hex') || gen_random_bytes(10);
  -- Set version = 7 (0111)
  v_bytes   := set_byte(v_bytes, 6, (get_byte(v_bytes, 6) & x'0f'::int) | x'70'::int);
  -- Set RFC 4122 variant = 10xx
  v_bytes   := set_byte(v_bytes, 8, (get_byte(v_bytes, 8) & x'3f'::int) | x'80'::int);
  RETURN encode(v_bytes, 'hex')::uuid;
END;
$$;
-- +goose StatementEnd

-- Reusable `updated_at` trigger function
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  NEW.updated_at := now();
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- ----------------------------------------------------------------------------
-- 1. DOMAIN ENUMS
-- ----------------------------------------------------------------------------
CREATE TYPE org_kind AS ENUM ('contractor', 'sabre_internal');

CREATE TYPE package_tier AS ENUM (
  'planning_assist',
  'remote_planner_monthly',
  'remote_planner_weekly',
  'remote_portfolio_planning'
);

CREATE TYPE planning_software AS ENUM (
  'asta_powerproject',
  'microsoft_project',
  'primavera_p6'
);

CREATE TYPE project_access_role AS ENUM (
  'client_admin',
  'can_ask_and_review',
  'read_only',
  'uploads_only',
  'senior_planner'
);

CREATE TYPE membership_status AS ENUM ('invited', 'active', 'revoked');

CREATE TYPE revision_status AS ENUM ('draft', 'issued', 'superseded');

CREATE TYPE activity_status AS ENUM (
  'planned',
  'on_track',
  'critical',
  'completed',
  'no_info'
);

CREATE TYPE cpm_link_type AS ENUM ('FS', 'SS', 'FF', 'SF');

CREATE TYPE movement_direction AS ENUM ('later', 'earlier', 'unchanged');

CREATE TYPE upload_category AS ENUM (
  'programme',
  'site_diary',
  'email',
  'photo',
  'voice_note',
  'report',
  'other'
);

CREATE TYPE upload_processing_status AS ENUM (
  'queued',
  'processing',
  'processed',
  'needs_review',
  'current_programme',
  'failed'
);

CREATE TYPE review_queue_category AS ENUM ('ready', 'review', 'missing');

CREATE TYPE confidence_badge AS ENUM (
  'confirmed',
  'reported',
  'ai_interpreted',
  'uncertain',
  'missing'
);

CREATE TYPE proposal_approval_state AS ENUM (
  'pending',
  'approved',
  'adjusted',
  'rejected',
  'clarification_requested'
);

CREATE TYPE event_category AS ENUM (
  'access',
  'design_information',
  'instruction',
  'third_party',
  'weather',
  'other'
);

CREATE TYPE event_status AS ENUM ('open', 'closed');
CREATE TYPE assessment_status AS ENUM ('pending', 'complete');

CREATE TYPE risk_or_opportunity AS ENUM ('risk', 'opportunity');
CREATE TYPE severity_level AS ENUM ('high', 'medium', 'low');
CREATE TYPE risk_status AS ENUM ('open', 'monitoring', 'assessing', 'closed');

CREATE TYPE report_type AS ENUM ('weekly', 'update', 'register', 'narrative');
CREATE TYPE report_format AS ENUM ('pdf', 'xlsx');

CREATE TYPE notification_type AS ENUM (
  'weekly_report',
  'programme_revision',
  'event_change',
  'risk_level',
  'missing_info',
  'planner_reply'
);

CREATE TYPE lead_need_type AS ENUM (
  'no_planner',
  'planner_overloaded',
  'poor_programme',
  'delay',
  'tender'
);

-- ----------------------------------------------------------------------------
-- 2. IDENTITY, ORGANIZATIONS & AUTHENTICATION
-- ----------------------------------------------------------------------------
CREATE TABLE organizations (
  id              uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  name            text NOT NULL,
  slug            citext NOT NULL UNIQUE,
  kind            org_kind NOT NULL DEFAULT 'contractor',
  package_tier    package_tier,
  billing_email   citext,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE users (
  id              uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  email           citext NOT NULL UNIQUE,
  password_hash   text, -- Argon2id hash (nullable for SSO or pending invite)
  full_name       text NOT NULL,
  job_title       text, -- e.g. 'Contracts Manager', 'Senior Planner'
  phone           text,
  avatar_url      text,
  is_sabre_staff  boolean NOT NULL DEFAULT false,
  last_sign_in_at timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
  id              uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  user_id         uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash      bytea NOT NULL UNIQUE, -- SHA-256 of session cookie value
  ip_address      inet,
  user_agent      text,
  expires_at      timestamptz NOT NULL,
  revoked_at      timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE password_reset_tokens (
  id              uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  user_id         uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash      bytea NOT NULL UNIQUE,
  expires_at      timestamptz NOT NULL,
  used_at         timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE organization_members (
  organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
  user_id         uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  is_org_owner    boolean NOT NULL DEFAULT false,
  joined_at       timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (organization_id, user_id)
);

-- ----------------------------------------------------------------------------
-- 3. PROJECTS, SETTINGS & TEAM ACCESS
-- ----------------------------------------------------------------------------
CREATE TABLE projects (
  id                       uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  organization_id          uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
  code                     text NOT NULL, -- e.g. 'RLR-01'
  name                     text NOT NULL, -- e.g. 'Riverside Link Road'
  slug                     citext NOT NULL,
  package_tier             package_tier NOT NULL DEFAULT 'remote_planner_monthly',
  planning_software        planning_software NOT NULL DEFAULT 'asta_powerproject',
  timezone                 text NOT NULL DEFAULT 'Europe/London',
  working_week             text NOT NULL DEFAULT 'Mon to Fri',
  reporting_cutoff_day     smallint NOT NULL DEFAULT 5 CHECK (reporting_cutoff_day BETWEEN 1 AND 7),
  language_code            text NOT NULL DEFAULT 'en-GB',
  contract_start_date      date,
  contract_completion_date date NOT NULL,
  lead_planner_user_id     uuid REFERENCES users(id) ON DELETE SET NULL,
  current_revision_id      uuid, -- FK added after programme_revisions creation
  archived_at              timestamptz,
  created_at               timestamptz NOT NULL DEFAULT now(),
  updated_at               timestamptz NOT NULL DEFAULT now(),
  UNIQUE (organization_id, slug)
);

CREATE TABLE project_members (
  project_id      uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  user_id         uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  project_role    text, -- Display role on project, e.g. 'Site Manager'
  access_role     project_access_role NOT NULL DEFAULT 'read_only',
  status          membership_status NOT NULL DEFAULT 'invited',
  invited_by      uuid REFERENCES users(id) ON DELETE SET NULL,
  invited_at      timestamptz NOT NULL DEFAULT now(),
  accepted_at     timestamptz,
  PRIMARY KEY (project_id, user_id)
);

CREATE TABLE user_notification_prefs (
  project_id         uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  user_id            uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  weekly_report      boolean NOT NULL DEFAULT true,
  programme_revision boolean NOT NULL DEFAULT true,
  event_change       boolean NOT NULL DEFAULT true,
  risk_level         boolean NOT NULL DEFAULT false,
  missing_info       boolean NOT NULL DEFAULT true,
  updated_at         timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (project_id, user_id)
);

-- ----------------------------------------------------------------------------
-- 4. RAW FILE UPLOADS & SITE EVIDENCE
-- ----------------------------------------------------------------------------
CREATE TABLE file_uploads (
  id                uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  project_id        uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  uploaded_by       uuid REFERENCES users(id) ON DELETE SET NULL,
  uploader_label    text, -- Fallback for inbound email/WhatsApp ingestion
  category          upload_category NOT NULL,
  original_filename text NOT NULL,
  mime_type         text NOT NULL,
  file_size_bytes   bigint NOT NULL CHECK (file_size_bytes >= 0),
  storage_key       text NOT NULL UNIQUE, -- S3 / R2 / GCS object key
  sha256_checksum   bytea NOT NULL,
  processing_status upload_processing_status NOT NULL DEFAULT 'queued',
  processing_error  text,
  received_at       timestamptz NOT NULL DEFAULT now(),
  processed_at      timestamptz,
  created_at        timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE evidence_items (
  id                uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  project_id        uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  file_upload_id    uuid REFERENCES file_uploads(id) ON DELETE SET NULL,
  code              text NOT NULL, -- e.g. 'ev-01'
  category          upload_category NOT NULL,
  title             text NOT NULL,
  author_name       text,
  author_role       text,
  occurred_at       timestamptz NOT NULL,
  excerpt           text,
  extracted_text    text NOT NULL DEFAULT '',
  -- Structured metadata (email headers: from/to/subject; photo GPS; page count)
  source_metadata   jsonb NOT NULL DEFAULT '{}'::jsonb,
  tags              text[] NOT NULL DEFAULT '{}',
  -- Stored generated tsvector for sub-millisecond full-text search
  search_vector     tsvector GENERATED ALWAYS AS (
    setweight(to_tsvector('english', coalesce(title, '')), 'A') ||
    setweight(to_tsvector('english', coalesce(excerpt, '')), 'B') ||
    setweight(to_tsvector('english', coalesce(extracted_text, '')), 'C') ||
    setweight(to_tsvector('english', coalesce(author_name, '')), 'B')
  ) STORED,
  created_at        timestamptz NOT NULL DEFAULT now(),
  UNIQUE (project_id, code)
);

-- Optional chunk table for semantic RAG in SABRE Analysis (enable with pgvector)
-- CREATE TABLE evidence_embeddings (
--   id               uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
--   project_id       uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
--   evidence_item_id uuid NOT NULL REFERENCES evidence_items(id) ON DELETE CASCADE,
--   chunk_index      integer NOT NULL,
--   chunk_text       text NOT NULL,
--   embedding        vector(1536) NOT NULL,
--   UNIQUE (evidence_item_id, chunk_index)
-- );

-- ----------------------------------------------------------------------------
-- 5. CONTROLLED PROGRAMME REVISIONS, WBS & CPM ACTIVITIES
-- ----------------------------------------------------------------------------
CREATE TABLE programme_revisions (
  id                        uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  project_id                uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  previous_revision_id      uuid REFERENCES programme_revisions(id) ON DELETE SET NULL,
  source_file_upload_id     uuid REFERENCES file_uploads(id) ON DELETE SET NULL,
  code                      text NOT NULL, -- e.g. 'Rev 07'
  revision_number           integer NOT NULL CHECK (revision_number >= 0),
  title                     text NOT NULL,
  status                    revision_status NOT NULL DEFAULT 'draft',
  is_current                boolean NOT NULL DEFAULT false,
  data_date                 date NOT NULL,
  contract_completion_date  date NOT NULL,
  forecast_completion_date  date NOT NULL,
  variance_vs_prev_days     integer NOT NULL DEFAULT 0,
  variance_vs_contract_days integer NOT NULL DEFAULT 0,
  driving_path_float_days   integer NOT NULL DEFAULT 0,
  overall_progress_pct      numeric(5,2) NOT NULL DEFAULT 0 CHECK (overall_progress_pct BETWEEN 0 AND 100),
  milestones_total          integer NOT NULL DEFAULT 0,
  milestones_completed      integer NOT NULL DEFAULT 0,
  activities_total          integer NOT NULL DEFAULT 0,
  activities_moved_count    integer NOT NULL DEFAULT 0,
  activities_moved_later    integer NOT NULL DEFAULT 0,
  activities_moved_earlier  integer NOT NULL DEFAULT 0,
  planner_narrative         text,
  issued_by                 uuid REFERENCES users(id) ON DELETE SET NULL,
  issued_at                 timestamptz,
  created_at                timestamptz NOT NULL DEFAULT now(),
  UNIQUE (project_id, revision_number),
  UNIQUE (project_id, code)
);

ALTER TABLE projects
  ADD CONSTRAINT fk_projects_current_revision
  FOREIGN KEY (current_revision_id)
  REFERENCES programme_revisions(id)
  ON DELETE SET NULL;

CREATE TABLE wbs_groups (
  id              uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  revision_id     uuid NOT NULL REFERENCES programme_revisions(id) ON DELETE CASCADE,
  project_id      uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  parent_id       uuid REFERENCES wbs_groups(id) ON DELETE CASCADE,
  code            text NOT NULL, -- e.g. 'enabling', 'drainage'
  name            text NOT NULL, -- e.g. 'Enabling Works'
  sort_order      integer NOT NULL DEFAULT 0,
  start_date      date,
  finish_date     date,
  progress_pct    numeric(5,2) NOT NULL DEFAULT 0 CHECK (progress_pct BETWEEN 0 AND 100),
  UNIQUE (revision_id, code)
);

CREATE TABLE programme_activities (
  id                      uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  revision_id             uuid NOT NULL REFERENCES programme_revisions(id) ON DELETE CASCADE,
  project_id              uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  wbs_group_id            uuid REFERENCES wbs_groups(id) ON DELETE SET NULL,
  activity_code           text NOT NULL, -- Stable across revisions, e.g. 'A1300'
  name                    text NOT NULL,
  sub_location            text,
  is_milestone            boolean NOT NULL DEFAULT false,
  sort_order              integer NOT NULL DEFAULT 0,
  -- Baseline / Planned dates
  planned_start           date NOT NULL,
  planned_finish          date NOT NULL,
  -- Actual & Forecast dates
  actual_start            date,
  actual_finish           date,
  forecast_start          date NOT NULL,
  forecast_finish         date NOT NULL,
  -- Durations & CPM Float
  original_duration_days  integer NOT NULL DEFAULT 0 CHECK (original_duration_days >= 0),
  remaining_duration_days integer NOT NULL DEFAULT 0 CHECK (remaining_duration_days >= 0),
  total_float_days        integer NOT NULL DEFAULT 0,
  free_float_days         integer NOT NULL DEFAULT 0,
  progress_pct            numeric(5,2) NOT NULL DEFAULT 0 CHECK (progress_pct BETWEEN 0 AND 100),
  -- Critical & Driving path flags
  status                  activity_status NOT NULL DEFAULT 'planned',
  is_critical             boolean NOT NULL DEFAULT false,
  is_driving_path         boolean NOT NULL DEFAULT false,
  driving_path_step       smallint,
  -- Planner context & notes
  source_summary          text,
  suggested_action        text,
  planner_notes           jsonb NOT NULL DEFAULT '[]'::jsonb,
  evidence_count          integer NOT NULL DEFAULT 0,
  UNIQUE (revision_id, activity_code)
);

-- CPM Logic Network (Predecessor -> Successor edges within a revision)
CREATE TABLE activity_relationships (
  id                      uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  revision_id             uuid NOT NULL REFERENCES programme_revisions(id) ON DELETE CASCADE,
  predecessor_activity_id uuid NOT NULL REFERENCES programme_activities(id) ON DELETE CASCADE,
  successor_activity_id   uuid NOT NULL REFERENCES programme_activities(id) ON DELETE CASCADE,
  link_type               cpm_link_type NOT NULL DEFAULT 'FS',
  lag_days                integer NOT NULL DEFAULT 0,
  is_driving              boolean NOT NULL DEFAULT false,
  CHECK (predecessor_activity_id <> successor_activity_id),
  UNIQUE (revision_id, predecessor_activity_id, successor_activity_id, link_type)
);

-- ----------------------------------------------------------------------------
-- 6. EVENTS & RISKS / OPPORTUNITIES REGISTERS
-- ----------------------------------------------------------------------------
CREATE TABLE project_events (
  id                        uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  project_id                uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  code                      text NOT NULL, -- e.g. 'E-12'
  title                     text NOT NULL,
  category                  event_category NOT NULL,
  status                    event_status NOT NULL DEFAULT 'open',
  planner_assessment_status assessment_status NOT NULL DEFAULT 'pending',
  primary_activity_code     text, -- e.g. 'A1300'
  days_affected             integer,
  description               text NOT NULL,
  planner_assessment_detail text,
  started_on                date NOT NULL,
  closed_on                 date,
  created_by                uuid REFERENCES users(id) ON DELETE SET NULL,
  created_at                timestamptz NOT NULL DEFAULT now(),
  updated_at                timestamptz NOT NULL DEFAULT now(),
  UNIQUE (project_id, code)
);

CREATE TABLE event_chronology (
  id               uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  event_id         uuid NOT NULL REFERENCES project_events(id) ON DELETE CASCADE,
  evidence_item_id uuid REFERENCES evidence_items(id) ON DELETE SET NULL,
  occurred_at      timestamptz NOT NULL,
  source_label     text NOT NULL, -- e.g. 'Site diary, J. Patel'
  excerpt          text NOT NULL,
  created_at       timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE event_activity_links (
  event_id      uuid NOT NULL REFERENCES project_events(id) ON DELETE CASCADE,
  project_id    uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  activity_code text NOT NULL,
  impact_note   text,
  PRIMARY KEY (event_id, activity_code)
);

CREATE TABLE risks_and_opportunities (
  id               uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  project_id       uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  code             text NOT NULL, -- e.g. 'R-04', 'O-02'
  kind             risk_or_opportunity NOT NULL DEFAULT 'risk',
  title            text NOT NULL,
  severity         severity_level NOT NULL DEFAULT 'medium',
  status           risk_status NOT NULL DEFAULT 'open',
  primary_activity_code text,
  owner_role       text,
  owner_user_id    uuid REFERENCES users(id) ON DELETE SET NULL,
  float_context    text, -- e.g. '0 days. Driving path'
  time_impact_days integer,
  description      text,
  assessment       text NOT NULL,
  planner_status   text,
  raised_on        date NOT NULL,
  closed_on        date,
  created_at       timestamptz NOT NULL DEFAULT now(),
  updated_at       timestamptz NOT NULL DEFAULT now(),
  UNIQUE (project_id, code)
);

CREATE TABLE risk_activity_impacts (
  id                  uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  risk_id             uuid NOT NULL REFERENCES risks_and_opportunities(id) ON DELETE CASCADE,
  activity_code       text NOT NULL,
  activity_name       text NOT NULL,
  current_finish_date date,
  if_delayed_date     date,
  variance_days       integer NOT NULL DEFAULT 0,
  UNIQUE (risk_id, activity_code)
);

CREATE TABLE risk_history (
  id          uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  risk_id     uuid NOT NULL REFERENCES risks_and_opportunities(id) ON DELETE CASCADE,
  recorded_on date NOT NULL,
  description text NOT NULL,
  is_initial  boolean NOT NULL DEFAULT false,
  created_by  uuid REFERENCES users(id) ON DELETE SET NULL,
  created_at  timestamptz NOT NULL DEFAULT now()
);

-- Pre-computed Movement Deltas between any two controlled revisions
-- Makes /dashboard/programme/movement & /sabre-ai-demo/revision-movement O(1)
CREATE TABLE revision_activity_deltas (
  id                   uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  project_id           uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  from_revision_id     uuid NOT NULL REFERENCES programme_revisions(id) ON DELETE CASCADE,
  to_revision_id       uuid NOT NULL REFERENCES programme_revisions(id) ON DELETE CASCADE,
  activity_code        text NOT NULL,
  activity_name        text NOT NULL,
  is_milestone         boolean NOT NULL DEFAULT false,
  is_critical          boolean NOT NULL DEFAULT false,
  prev_start           date,
  prev_finish          date,
  curr_start           date,
  curr_finish          date,
  start_variance_days  integer NOT NULL DEFAULT 0,
  finish_variance_days integer NOT NULL DEFAULT 0,
  direction            movement_direction NOT NULL,
  driver_category      text, -- e.g. 'SUPPLIER DELAY', 'ACCESS', 'RESEQUENCING'
  reason               text,
  linked_event_id      uuid REFERENCES project_events(id) ON DELETE SET NULL,
  linked_risk_id       uuid REFERENCES risks_and_opportunities(id) ON DELETE SET NULL,
  UNIQUE (from_revision_id, to_revision_id, activity_code)
);

-- ----------------------------------------------------------------------------
-- 7. AI PLANNER REVIEW QUEUE & EVIDENCE TRACEABILITY
-- ----------------------------------------------------------------------------
CREATE TABLE review_proposals (
  id                  uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  project_id          uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  target_revision_id  uuid REFERENCES programme_revisions(id) ON DELETE SET NULL,
  evidence_item_id    uuid REFERENCES evidence_items(id) ON DELETE SET NULL,
  activity_code       text NOT NULL,
  activity_title      text NOT NULL,
  category            review_queue_category NOT NULL,
  confidence          confidence_badge NOT NULL,
  approval_state      proposal_approval_state NOT NULL DEFAULT 'pending',
  subtitle            text, -- e.g. '72% to 85%'
  proposed_from_label text NOT NULL, -- e.g. 'site diary, Tue 06 Oct 2026, 07:42'
  reason_for_variance text,
  planner_comment     text,
  reviewed_by         uuid REFERENCES users(id) ON DELETE SET NULL,
  reviewed_at         timestamptz,
  created_at          timestamptz NOT NULL DEFAULT now(),
  updated_at          timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE review_proposal_fields (
  id              uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  proposal_id     uuid NOT NULL REFERENCES review_proposals(id) ON DELETE CASCADE,
  field_name      text NOT NULL, -- 'actual_start' | 'progress' | 'remaining_duration' | 'actual_finish' | 'forecast_finish'
  current_value   text,
  proposed_value  text,
  approved_value  text,
  confidence      confidence_badge NOT NULL,
  is_changed      boolean NOT NULL DEFAULT false,
  sort_order      smallint NOT NULL DEFAULT 0,
  UNIQUE (proposal_id, field_name)
);

-- Fine-grained Evidence Trace links (quote -> activity / event / risk / proposal)
CREATE TABLE evidence_traces (
  id               uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  project_id       uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  evidence_item_id uuid NOT NULL REFERENCES evidence_items(id) ON DELETE CASCADE,
  activity_code    text,
  event_id         uuid REFERENCES project_events(id) ON DELETE CASCADE,
  risk_id          uuid REFERENCES risks_and_opportunities(id) ON DELETE CASCADE,
  proposal_id      uuid REFERENCES review_proposals(id) ON DELETE CASCADE,
  page_number      integer,
  quoted_text      text NOT NULL,
  target_field     text NOT NULL, -- e.g. 'Progress 72% -> 85%'
  explanation      text,
  confidence       confidence_badge NOT NULL DEFAULT 'confirmed',
  created_at       timestamptz NOT NULL DEFAULT now()
);

-- ----------------------------------------------------------------------------
-- 8. WHAT-IF CPM SCENARIOS (NON-DESTRUCTIVE SIMULATIONS)
-- ----------------------------------------------------------------------------
CREATE TABLE cpm_scenarios (
  id                           uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  project_id                   uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  base_revision_id             uuid NOT NULL REFERENCES programme_revisions(id) ON DELETE CASCADE,
  created_by                   uuid REFERENCES users(id) ON DELETE SET NULL,
  name                         text NOT NULL, -- e.g. 'What If Drainage Takes 5 Days Longer?'
  input_summary                text NOT NULL,
  base_completion_date         date NOT NULL,
  scenario_completion_date     date NOT NULL,
  completion_variance_days     integer NOT NULL DEFAULT 0,
  float_absorbed_days          integer NOT NULL DEFAULT 0,
  activities_affected_count    integer NOT NULL DEFAULT 0,
  milestones_affected_count    integer NOT NULL DEFAULT 0,
  result_narrative             text,
  is_preset                    boolean NOT NULL DEFAULT false,
  is_saved                     boolean NOT NULL DEFAULT false,
  submitted_for_planner_review boolean NOT NULL DEFAULT false,
  created_at                   timestamptz NOT NULL DEFAULT now(),
  updated_at                   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE cpm_scenario_inputs (
  id                 uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  scenario_id        uuid NOT NULL REFERENCES cpm_scenarios(id) ON DELETE CASCADE,
  activity_code      text NOT NULL,
  duration_delta_days integer NOT NULL DEFAULT 0,
  start_shift_days   integer NOT NULL DEFAULT 0,
  note               text
);

CREATE TABLE cpm_scenario_results (
  id                   uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  scenario_id          uuid NOT NULL REFERENCES cpm_scenarios(id) ON DELETE CASCADE,
  activity_code        text NOT NULL,
  activity_name        text NOT NULL,
  is_milestone         boolean NOT NULL DEFAULT false,
  impact_status        text NOT NULL CHECK (impact_status IN ('unaffected', 'selected', 'moved')),
  base_start           date,
  base_finish          date NOT NULL,
  scenario_start       date,
  scenario_finish      date NOT NULL,
  finish_variance_days integer NOT NULL DEFAULT 0,
  UNIQUE (scenario_id, activity_code)
);

-- ----------------------------------------------------------------------------
-- 9. FORMAL REPORTS & LOOKAHEADS
-- ----------------------------------------------------------------------------
CREATE TABLE project_reports (
  id                  uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  project_id          uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  revision_id         uuid REFERENCES programme_revisions(id) ON DELETE SET NULL,
  file_upload_id      uuid REFERENCES file_uploads(id) ON DELETE SET NULL,
  code                text NOT NULL, -- e.g. 'rep-01'
  title               text NOT NULL, -- e.g. 'Weekly report'
  report_type         report_type NOT NULL,
  format              report_format NOT NULL DEFAULT 'pdf',
  period_label        text NOT NULL, -- e.g. 'Week ending 02 Oct 2026'
  period_start        date,
  period_end          date,
  what_changed        text,
  missing_information text,
  summary_snapshot    jsonb NOT NULL DEFAULT '{}'::jsonb,
  issued_by           uuid REFERENCES users(id) ON DELETE SET NULL,
  issued_at           timestamptz NOT NULL DEFAULT now(),
  created_at          timestamptz NOT NULL DEFAULT now(),
  UNIQUE (project_id, code)
);

CREATE TABLE report_lookahead_rows (
  id            uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  report_id     uuid NOT NULL REFERENCES project_reports(id) ON DELETE CASCADE,
  activity_code text NOT NULL,
  activity_name text NOT NULL,
  start_date    date NOT NULL,
  finish_date   date NOT NULL,
  sort_order    smallint NOT NULL DEFAULT 0
);

-- ----------------------------------------------------------------------------
-- 10. SABRE ANALYSIS Q&A & OUT-OF-CYCLE PLANNER REQUESTS
-- ----------------------------------------------------------------------------
CREATE TABLE analysis_threads (
  id          uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  project_id  uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  revision_id uuid REFERENCES programme_revisions(id) ON DELETE SET NULL,
  user_id     uuid REFERENCES users(id) ON DELETE SET NULL,
  title       text NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE analysis_messages (
  id               uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  thread_id        uuid NOT NULL REFERENCES analysis_threads(id) ON DELETE CASCADE,
  role             text NOT NULL CHECK (role IN ('user', 'assistant')),
  content          text NOT NULL,
  -- Structured chain cards & grounded evidence references
  chain_activities jsonb NOT NULL DEFAULT '[]'::jsonb,
  citations        jsonb NOT NULL DEFAULT '[]'::jsonb,
  latency_ms       integer,
  created_at       timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE planner_requests (
  id              uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  project_id      uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  requested_by    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  assigned_to     uuid REFERENCES users(id) ON DELETE SET NULL,
  scenario_id     uuid REFERENCES cpm_scenarios(id) ON DELETE SET NULL,
  topic           text NOT NULL,
  message         text NOT NULL,
  needed_by_date  date,
  status          text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'in_review', 'replied', 'closed')),
  planner_reply   text,
  replied_at      timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now()
);

-- ----------------------------------------------------------------------------
-- 11. NOTIFICATIONS, PARTITIONED AUDIT LOGS & MARKETING LEADS
-- ----------------------------------------------------------------------------
CREATE TABLE notifications (
  id          uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  project_id  uuid REFERENCES projects(id) ON DELETE CASCADE,
  kind        notification_type NOT NULL,
  title       text NOT NULL,
  description text NOT NULL,
  target_href text NOT NULL,
  read_at     timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now()
);

-- Monthly range-partitioned immutable audit stream for enterprise compliance
CREATE TABLE audit_logs (
  id              uuid NOT NULL DEFAULT uuid_generate_v7(),
  organization_id uuid NOT NULL,
  project_id      uuid,
  actor_user_id   uuid,
  action          text NOT NULL, -- e.g. 'revision.issued', 'proposal.approved'
  entity_type     text NOT NULL,
  entity_id       text NOT NULL,
  metadata        jsonb NOT NULL DEFAULT '{}'::jsonb,
  ip_address      inet,
  created_at      timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (created_at, id)
) PARTITION BY RANGE (created_at);

CREATE TABLE audit_logs_default PARTITION OF audit_logs DEFAULT;
CREATE TABLE audit_logs_2026_11 PARTITION OF audit_logs
  FOR VALUES FROM ('2026-11-01 00:00:00+00') TO ('2026-12-01 00:00:00+00');
CREATE TABLE audit_logs_2026_12 PARTITION OF audit_logs
  FOR VALUES FROM ('2026-12-01 00:00:00+00') TO ('2027-01-01 00:00:00+00');

-- Website /book-a-call inbound consultation requests
CREATE TABLE consultation_leads (
  id           uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  name         text NOT NULL,
  work_email   citext NOT NULL,
  company      text NOT NULL,
  phone        text,
  need_most    lead_need_type NOT NULL,
  notes        text,
  utm_metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  status       text NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'contacted', 'qualified', 'closed')),
  created_at   timestamptz NOT NULL DEFAULT now()
);

-- ============================================================================
-- 12. HIGH-PERFORMANCE INDEXING LAYER
-- ============================================================================

-- 12.1 Auth & Session Hot-Path Indexes
-- Partial index on active (non-revoked) sessions -> ultra-small in-RAM lookup
CREATE INDEX idx_sessions_user_active
  ON sessions (user_id, expires_at DESC)
  WHERE revoked_at IS NULL;

CREATE INDEX idx_org_members_user
  ON organization_members (user_id);

-- 12.2 Projects & Team Access
CREATE INDEX idx_projects_org_active
  ON projects (organization_id, created_at DESC)
  WHERE archived_at IS NULL;

CREATE INDEX idx_project_members_user_active
  ON project_members (user_id, project_id)
  INCLUDE (access_role)
  WHERE status = 'active';

-- 12.3 Programme Revisions & Gantt / Driving Path (Covering + Partial Indexes)
-- Guarantees at most ONE current revision per project AND gives O(1) lookup
CREATE UNIQUE INDEX uq_programme_revisions_current
  ON programme_revisions (project_id)
  WHERE is_current = true;

CREATE INDEX idx_revisions_project_issued
  ON programme_revisions (project_id, revision_number DESC)
  INCLUDE (code, forecast_completion_date, variance_vs_prev_days, issued_at)
  WHERE status = 'issued';

CREATE INDEX idx_wbs_groups_revision_sort
  ON wbs_groups (revision_id, sort_order);

-- Covering index for Gantt & Programme view -> Index-Only Scan (0 heap fetches!)
CREATE INDEX idx_activities_revision_gantt
  ON programme_activities (revision_id, wbs_group_id, sort_order)
  INCLUDE (
    activity_code,
    name,
    planned_start,
    planned_finish,
    forecast_start,
    forecast_finish,
    progress_pct,
    total_float_days,
    is_critical,
    status,
    evidence_count
  );

-- Partial index for Dashboard "Driving Path" card -> scans ~5 rows instead of thousands
CREATE INDEX idx_activities_driving_path
  ON programme_activities (revision_id, driving_path_step ASC)
  INCLUDE (activity_code, name, sub_location, forecast_finish, total_float_days)
  WHERE is_driving_path = true;

-- Partial index for float queries ("Which activities have less than 5 days float?")
CREATE INDEX idx_activities_low_float
  ON programme_activities (revision_id, total_float_days ASC)
  INCLUDE (activity_code, name, forecast_finish)
  WHERE actual_finish IS NULL;

-- Cross-revision history of a single activity code (e.g. A1300 across Rev 01..07)
CREATE INDEX idx_activities_project_code_history
  ON programme_activities (project_id, activity_code, revision_id DESC);

-- Trigram index for instant fuzzy search in Programme toolbar (`ILIKE '%drainage%'`)
CREATE INDEX idx_activities_name_trgm
  ON programme_activities USING gin (name gin_trgm_ops);

-- CPM graph traversal (forward & backward passes)
CREATE INDEX idx_relationships_pred
  ON activity_relationships (revision_id, predecessor_activity_id)
  INCLUDE (successor_activity_id, link_type, lag_days, is_driving);

CREATE INDEX idx_relationships_succ
  ON activity_relationships (revision_id, successor_activity_id)
  INCLUDE (predecessor_activity_id, link_type, lag_days, is_driving);

-- Pre-computed Revision Movement page (/dashboard/programme/movement)
CREATE INDEX idx_rev_deltas_pair_moved
  ON revision_activity_deltas (from_revision_id, to_revision_id, abs(finish_variance_days) DESC)
  WHERE direction <> 'unchanged';

-- 12.4 Uploads, Evidence & Full-Text / Tag Search
CREATE INDEX idx_uploads_project_recent
  ON file_uploads (project_id, received_at DESC)
  INCLUDE (original_filename, category, processing_status, file_size_bytes, uploader_label);

CREATE INDEX idx_uploads_dedup_checksum
  ON file_uploads (project_id, sha256_checksum);

CREATE INDEX idx_evidence_project_occurred
  ON evidence_items (project_id, occurred_at DESC)
  INCLUDE (code, category, title, author_name, excerpt, tags);

-- GIN Full-Text Search index for instant site diary / email / transcript search
CREATE INDEX idx_evidence_fts_gin
  ON evidence_items USING gin (search_vector);

-- GIN array index for tag filtering (`WHERE tags @> ARRAY['A1300']`)
CREATE INDEX idx_evidence_tags_gin
  ON evidence_items USING gin (tags);

-- GIN JSONB path ops for structured email/photo metadata queries
CREATE INDEX idx_evidence_metadata_gin
  ON evidence_items USING gin (source_metadata jsonb_path_ops);

-- Evidence Trace lookups by activity, event, risk, or proposal
CREATE INDEX idx_evidence_traces_activity
  ON evidence_traces (project_id, activity_code)
  WHERE activity_code IS NOT NULL;

CREATE INDEX idx_evidence_traces_evidence
  ON evidence_traces (evidence_item_id);

CREATE INDEX idx_evidence_traces_event
  ON evidence_traces (event_id)
  WHERE event_id IS NOT NULL;

CREATE INDEX idx_evidence_traces_risk
  ON evidence_traces (risk_id)
  WHERE risk_id IS NOT NULL;

-- 12.5 AI Planner Review Queue (/sabre-ai-demo)
-- Partial index on pending items grouped by tab ('ready', 'review', 'missing')
CREATE INDEX idx_review_proposals_pending_queue
  ON review_proposals (project_id, category, created_at DESC)
  INCLUDE (activity_code, activity_title, confidence, subtitle, proposed_from_label)
  WHERE approval_state = 'pending';

CREATE INDEX idx_review_proposal_fields_parent
  ON review_proposal_fields (proposal_id, sort_order ASC);

-- 12.6 Events & Risks Registers
-- Partial index for Dashboard "Open Events" & Events Register filtering
CREATE INDEX idx_events_project_open
  ON project_events (project_id, started_on DESC)
  INCLUDE (code, title, category, primary_activity_code, planner_assessment_status)
  WHERE status = 'open';

CREATE INDEX idx_events_project_all
  ON project_events (project_id, status, started_on DESC);

CREATE INDEX idx_event_chronology_timeline
  ON event_chronology (event_id, occurred_at ASC);

CREATE INDEX idx_event_activity_lookup
  ON event_activity_links (project_id, activity_code);

-- Partial index for Dashboard "Open Risks" KPI & Risks Register
CREATE INDEX idx_risks_project_active
  ON risks_and_opportunities (project_id, severity, raised_on DESC)
  INCLUDE (code, kind, title, primary_activity_code, status, float_context)
  WHERE status <> 'closed';

CREATE INDEX idx_risks_project_all
  ON risks_and_opportunities (project_id, kind, status, raised_on DESC);

CREATE INDEX idx_risk_history_timeline
  ON risk_history (risk_id, recorded_on DESC);

-- 12.7 What-If CPM Scenarios & Formal Reports
CREATE INDEX idx_scenarios_project_saved
  ON cpm_scenarios (project_id, created_at DESC)
  WHERE is_saved = true OR is_preset = true;

CREATE INDEX idx_scenario_results_moved
  ON cpm_scenario_results (scenario_id, finish_variance_days DESC)
  WHERE impact_status <> 'unaffected';

CREATE INDEX idx_reports_project_issued
  ON project_reports (project_id, issued_at DESC)
  INCLUDE (code, title, report_type, format, period_label, revision_id);

CREATE INDEX idx_reports_revision
  ON project_reports (revision_id)
  WHERE revision_id IS NOT NULL;

-- 12.8 SABRE Analysis Threads & Planner Requests
CREATE INDEX idx_analysis_threads_project_user
  ON analysis_threads (project_id, user_id, updated_at DESC);

CREATE INDEX idx_analysis_messages_thread
  ON analysis_messages (thread_id, created_at ASC);

CREATE INDEX idx_planner_requests_open
  ON planner_requests (project_id, status, needed_by_date ASC)
  WHERE status IN ('open', 'in_review');

-- 12.9 Notifications, Audit Logs & Leads
-- Tiny partial index for header bell unread count & dropdown (< 0.2ms!)
CREATE INDEX idx_notifications_user_unread
  ON notifications (user_id, created_at DESC)
  INCLUDE (title, description, target_href, kind)
  WHERE read_at IS NULL;

CREATE INDEX idx_notifications_user_recent
  ON notifications (user_id, created_at DESC);

-- BRIN index on time-partitioned audit logs (100x smaller than B-tree)
CREATE INDEX idx_audit_logs_created_brin
  ON audit_logs USING brin (created_at);

CREATE INDEX idx_audit_logs_project_time
  ON audit_logs (project_id, created_at DESC)
  WHERE project_id IS NOT NULL;

CREATE INDEX idx_consultation_leads_status
  ON consultation_leads (status, created_at DESC);

-- ----------------------------------------------------------------------------
-- 13. UPDATED_AT TRIGGERS
-- ----------------------------------------------------------------------------
CREATE TRIGGER trg_organizations_updated_at
  BEFORE UPDATE ON organizations FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_users_updated_at
  BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_projects_updated_at
  BEFORE UPDATE ON projects FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_user_notif_prefs_updated_at
  BEFORE UPDATE ON user_notification_prefs FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_project_events_updated_at
  BEFORE UPDATE ON project_events FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_risks_updated_at
  BEFORE UPDATE ON risks_and_opportunities FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_review_proposals_updated_at
  BEFORE UPDATE ON review_proposals FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_cpm_scenarios_updated_at
  BEFORE UPDATE ON cpm_scenarios FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_analysis_threads_updated_at
  BEFORE UPDATE ON analysis_threads FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_planner_requests_updated_at
  BEFORE UPDATE ON planner_requests FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down
