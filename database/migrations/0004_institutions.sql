CREATE TABLE organizations (
  id         bigserial PRIMARY KEY,
  name       text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
  staff_code text NOT NULL UNIQUE,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE organization_members (
  organization_id bigint NOT NULL REFERENCES organizations ON DELETE CASCADE,
  user_id         bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  role            text NOT NULL CHECK (role IN ('admin','instructor','student')),
  PRIMARY KEY (organization_id, user_id)
);
CREATE INDEX ON organization_members (user_id);
CREATE TABLE classes (
  id              bigserial PRIMARY KEY,
  organization_id bigint NOT NULL REFERENCES organizations ON DELETE CASCADE,
  instructor_id   bigint REFERENCES users ON DELETE SET NULL,
  name            text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
  join_code       text NOT NULL UNIQUE,
  created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON classes (organization_id);
CREATE TABLE class_members (
  class_id  bigint NOT NULL REFERENCES classes ON DELETE CASCADE,
  user_id   bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  joined_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (class_id, user_id)
);
CREATE INDEX ON class_members (user_id);
CREATE TABLE assignments (
  id         bigserial PRIMARY KEY,
  class_id   bigint NOT NULL REFERENCES classes ON DELETE CASCADE,
  title      text NOT NULL CHECK (length(title) BETWEEN 1 AND 100),
  due_at     timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON assignments (class_id);
CREATE TABLE assignment_challenges (
  assignment_id bigint NOT NULL REFERENCES assignments ON DELETE CASCADE,
  challenge_id  bigint NOT NULL REFERENCES challenges,
  PRIMARY KEY (assignment_id, challenge_id)
);
CREATE TABLE submission_feedback (
  id            bigserial PRIMARY KEY,
  submission_id bigint NOT NULL REFERENCES submissions ON DELETE CASCADE,
  author_id     bigint REFERENCES users ON DELETE SET NULL,
  comment       text NOT NULL CHECK (length(comment) BETWEEN 1 AND 2000),
  created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE notifications (
  id         bigserial PRIMARY KEY,
  user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  message    text NOT NULL,
  link       text NOT NULL,
  read_at    timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON notifications (user_id, id DESC);
CREATE TABLE certificates (
  id             bigserial PRIMARY KEY,
  number         text NOT NULL UNIQUE,
  user_id        bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  course_id      bigint NOT NULL REFERENCES courses,
  recipient_name text NOT NULL,
  issued_at      timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, course_id)
);
