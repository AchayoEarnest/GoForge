ALTER TABLE courses ADD COLUMN level text NOT NULL DEFAULT 'beginner'
  CHECK (level IN ('beginner','intermediate','advanced'));
