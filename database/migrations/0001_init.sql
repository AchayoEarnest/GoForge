CREATE TABLE users (
  id            bigserial PRIMARY KEY,
  email         text NOT NULL UNIQUE CHECK (email = lower(email)),
  name          text NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
  password_hash text NOT NULL,
  role          text NOT NULL DEFAULT 'student' CHECK (role IN ('student','instructor','admin')),
  verified_at   timestamptz,
  show_on_leaderboard boolean NOT NULL DEFAULT true,
  created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE sessions (
  token_hash text PRIMARY KEY,
  user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  expires_at timestamptz NOT NULL
);
CREATE INDEX ON sessions (user_id);
CREATE TABLE email_tokens (
  token_hash text PRIMARY KEY,
  user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  expires_at timestamptz NOT NULL
);
CREATE TABLE language_settings (
  language_id text PRIMARY KEY,
  enabled     boolean NOT NULL DEFAULT true
);
CREATE TABLE challenges (
  id         bigserial PRIMARY KEY,
  slug       text NOT NULL UNIQUE,
  title      text NOT NULL,
  difficulty text NOT NULL CHECK (difficulty IN ('beginner','easy','intermediate','advanced','expert')),
  category   text NOT NULL,
  xp         int  NOT NULL CHECK (xp > 0),
  body       jsonb NOT NULL,
  checker    text NOT NULL DEFAULT 'lines' CHECK (checker IN ('lines','float')),
  time_limit_ms int NOT NULL DEFAULT 4000 CHECK (time_limit_ms BETWEEN 500 AND 10000),
  position   int NOT NULL DEFAULT 0
);
CREATE TABLE challenge_test_cases (
  challenge_id bigint NOT NULL REFERENCES challenges ON DELETE CASCADE,
  position     int NOT NULL,
  input        text NOT NULL,
  expected     text NOT NULL,
  hidden       boolean NOT NULL,
  PRIMARY KEY (challenge_id, position)
);
CREATE TABLE execution_jobs (
  id           bigserial PRIMARY KEY,
  user_id      bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  kind         text NOT NULL CHECK (kind IN ('run','submit','format')),
  language     text NOT NULL,
  challenge_id bigint REFERENCES challenges,
  files        jsonb NOT NULL,
  stdin        text NOT NULL DEFAULT '',
  status       text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','running','completed','failed','timed_out','cancelled')),
  result       jsonb,
  idempotency_key text,
  created_at   timestamptz NOT NULL DEFAULT now(),
  started_at   timestamptz,
  finished_at  timestamptz,
  UNIQUE (user_id, idempotency_key)
);
CREATE INDEX ON execution_jobs (user_id, id DESC);
CREATE INDEX ON execution_jobs (status) WHERE status IN ('queued','running');
CREATE TABLE submissions (
  id           bigserial PRIMARY KEY,
  job_id       bigint NOT NULL UNIQUE REFERENCES execution_jobs ON DELETE CASCADE,
  user_id      bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  challenge_id bigint NOT NULL REFERENCES challenges,
  language     text NOT NULL,
  verdict      text NOT NULL,
  passed       int NOT NULL,
  total        int NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON submissions (user_id, challenge_id);
-- Append-only ledger. The unique key is what prevents duplicate rewards.
CREATE TABLE xp_transactions (
  id          bigserial PRIMARY KEY,
  user_id     bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  amount      int NOT NULL,
  source_type text NOT NULL,
  source_id   text NOT NULL,
  language    text,
  created_at  timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, source_type, source_id)
);
CREATE TABLE user_achievements (
  user_id     bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  achievement text NOT NULL,
  earned_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, achievement)
);
CREATE TABLE audit_logs (
  id         bigserial PRIMARY KEY,
  user_id    bigint REFERENCES users ON DELETE SET NULL,
  action     text NOT NULL,
  detail     text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now()
);
