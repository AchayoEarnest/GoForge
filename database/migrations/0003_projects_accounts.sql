ALTER TABLE email_tokens ADD COLUMN purpose text NOT NULL DEFAULT 'verify' CHECK (purpose IN ('verify','reset'));
CREATE TABLE projects (
  id         bigserial PRIMARY KEY,
  user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  name       text NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
  language   text NOT NULL,
  files      jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON projects (user_id, updated_at DESC);
CREATE TABLE project_versions (
  id         bigserial PRIMARY KEY,
  project_id bigint NOT NULL REFERENCES projects ON DELETE CASCADE,
  files      jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON project_versions (project_id, id DESC);
