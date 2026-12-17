ALTER TABLE challenges ADD COLUMN release_at timestamptz NOT NULL DEFAULT now();
CREATE TABLE competitions (
  id          bigserial PRIMARY KEY,
  title       text NOT NULL CHECK (length(title) BETWEEN 1 AND 100),
  description text NOT NULL DEFAULT '',
  starts_at   timestamptz NOT NULL,
  ends_at     timestamptz NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  CHECK (ends_at > starts_at)
);
CREATE TABLE competition_challenges (
  competition_id bigint NOT NULL REFERENCES competitions ON DELETE CASCADE,
  challenge_id   bigint NOT NULL REFERENCES challenges,
  PRIMARY KEY (competition_id, challenge_id)
);
CREATE TABLE competition_participants (
  competition_id bigint NOT NULL REFERENCES competitions ON DELETE CASCADE,
  user_id        bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  PRIMARY KEY (competition_id, user_id)
);
CREATE TABLE comments (
  id           bigserial PRIMARY KEY,
  challenge_id bigint NOT NULL REFERENCES challenges ON DELETE CASCADE,
  user_id      bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  body         text NOT NULL CHECK (length(body) BETWEEN 1 AND 2000),
  hidden       boolean NOT NULL DEFAULT false,
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON comments (challenge_id, id);
CREATE TABLE comment_reports (
  comment_id bigint NOT NULL REFERENCES comments ON DELETE CASCADE,
  user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  PRIMARY KEY (comment_id, user_id)
);
