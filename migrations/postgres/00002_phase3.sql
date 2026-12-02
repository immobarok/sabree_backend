-- +goose Up
ALTER TYPE proposal_approval_state ADD VALUE IF NOT EXISTS 'deferred';

ALTER TYPE upload_category ADD VALUE IF NOT EXISTS 'document';
ALTER TYPE upload_category ADD VALUE IF NOT EXISTS 'drawing';
ALTER TYPE upload_category ADD VALUE IF NOT EXISTS 'markup';
ALTER TYPE upload_category ADD VALUE IF NOT EXISTS 'chronex';

ALTER TABLE projects
  ADD COLUMN IF NOT EXISTS inbound_email citext UNIQUE,
  ADD COLUMN IF NOT EXISTS monthly_analysis_limit integer NOT NULL DEFAULT 100 CHECK (monthly_analysis_limit >= 0),
  ADD COLUMN IF NOT EXISTS monthly_deep_analysis_limit integer NOT NULL DEFAULT 10 CHECK (monthly_deep_analysis_limit >= 0),
  ADD COLUMN IF NOT EXISTS deep_analysis_enabled boolean NOT NULL DEFAULT false;

CREATE TYPE ai_model_tier AS ENUM ('sol', 'luna', 'astra');

CREATE TYPE ai_feature_kind AS ENUM (
  'classification',
  'transcription',
  'cutoff',
  'sabre_analysis',
  'deep_analysis'
);

CREATE TABLE ai_usage_logs (
  id            uuid PRIMARY KEY DEFAULT uuid_generate_v7(),
  project_id    uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  user_id       uuid REFERENCES users(id) ON DELETE SET NULL,
  model_tier    ai_model_tier NOT NULL,
  model_name    text NOT NULL,
  feature       ai_feature_kind NOT NULL,
  input_tokens  integer NOT NULL DEFAULT 0 CHECK (input_tokens >= 0),
  output_tokens integer NOT NULL DEFAULT 0 CHECK (output_tokens >= 0),
  created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_ai_usage_project_feature_time
  ON ai_usage_logs (project_id, feature, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS ai_usage_logs;
DROP TYPE IF EXISTS ai_feature_kind;
DROP TYPE IF EXISTS ai_model_tier;

ALTER TABLE projects
  DROP COLUMN IF EXISTS deep_analysis_enabled,
  DROP COLUMN IF EXISTS monthly_deep_analysis_limit,
  DROP COLUMN IF EXISTS monthly_analysis_limit,
  DROP COLUMN IF EXISTS inbound_email;
