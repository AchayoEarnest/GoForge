# Database

Migrations are in `database/migrations` and run when the API starts.

## Implemented
```mermaid
erDiagram
  users ||--o{ sessions : has
  users ||--o{ email_tokens : has
  users ||--o{ execution_jobs : owns
  users ||--o{ submissions : makes
  users ||--o{ xp_transactions : earns
  users ||--o{ user_achievements : unlocks
  users |o--o{ audit_logs : causes
  challenges ||--o{ challenge_test_cases : has
  challenges ||--o{ submissions : receives
  challenges |o--o{ execution_jobs : judged_by
  execution_jobs ||--o| submissions : produces
  courses ||--o{ lessons : has
  lessons ||--o{ quiz_questions : has
  lessons ||--o{ quiz_attempts : receives
  lessons ||--o{ lesson_progress : tracks
  users ||--o{ quiz_attempts : makes
  users ||--o{ lesson_progress : completes
  language_settings {
    text language_id PK
    boolean enabled
  }
```
A lesson's module is a column, and a quiz is the lesson's set of questions.
XP totals, levels and streaks are derived, so there is one source of truth.
`UNIQUE (user_id, source_type, source_id)` on the XP ledger blocks double rewards.

## Also implemented (migrations 0003 to 0005)
projects, project_versions, organizations, organization_members, classes, class_members,
assignments, assignment_challenges, submission_feedback, notifications, certificates,
competitions, competition_challenges, competition_participants, comments, comment_reports.
Every institution-owned query joins through `organization_members` or `class_members`.

## Planned (not created yet; some entities above already exist in simpler form)
```mermaid
erDiagram
  organizations ||--o{ organization_members : has
  users ||--o{ organization_members : joins
  organizations ||--o{ departments : has
  organizations ||--o{ cohorts : has
  cohorts ||--o{ classes : contains
  classes ||--o{ class_members : has
  organizations |o--o{ courses : owns
  courses ||--o{ enrollments : has
  users ||--o{ project_workspaces : owns
  project_workspaces ||--o{ project_files : contains
  classes ||--o{ assignments : set
  assignments ||--o{ assignment_submissions : receives
  competitions ||--o{ competition_participants : has
  competitions ||--o{ competition_challenges : includes
  users ||--o{ certificates : awarded
  users ||--o{ notifications : receives
  organizations |o--o{ subscriptions : holds
  subscriptions ||--o{ payment_transactions : paid_by
```
Tenant rule for that phase: every institution-owned row carries
`organization_id`, every query filters on it, and tests prove it.

## Backup and retention (to do)
No automation yet. Manual: `docker compose exec postgres pg_dump -U goforge -Fc goforge > backup.dump`.
Source code in `execution_jobs` is currently kept indefinitely.
