CREATE TABLE courses (
  id       bigserial PRIMARY KEY,
  slug     text NOT NULL UNIQUE,
  language text NOT NULL,
  title    text NOT NULL,
  summary  text NOT NULL,
  position int NOT NULL DEFAULT 0
);
CREATE TABLE lessons (
  id        bigserial PRIMARY KEY,
  course_id bigint NOT NULL REFERENCES courses ON DELETE CASCADE,
  slug      text NOT NULL,
  module    text NOT NULL,
  title     text NOT NULL,
  body      jsonb NOT NULL,
  position  int NOT NULL,
  UNIQUE (course_id, slug)
);
CREATE TABLE quiz_questions (
  lesson_id   bigint NOT NULL REFERENCES lessons ON DELETE CASCADE,
  position    int NOT NULL,
  prompt      text NOT NULL,
  options     jsonb NOT NULL,
  answer      int NOT NULL,
  explanation text NOT NULL,
  PRIMARY KEY (lesson_id, position)
);
CREATE TABLE quiz_attempts (
  id         bigserial PRIMARY KEY,
  user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  lesson_id  bigint NOT NULL REFERENCES lessons,
  score      int NOT NULL,
  total      int NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON quiz_attempts (user_id, lesson_id);
CREATE TABLE lesson_progress (
  user_id      bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  lesson_id    bigint NOT NULL REFERENCES lessons,
  completed_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, lesson_id)
);
