package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"goforge/internal/judge"
	"goforge/internal/language"
)

var (
	ErrBusy     = errors.New("you already have programs running; wait for them to finish")
	ErrDisabled = errors.New("this language is currently disabled")
)

type NewJob struct {
	UserID      int64
	Kind        string
	Language    string
	ChallengeID int64 // 0 for none
	Files       []language.File
	Stdin       string
	Key         string // optional idempotency key
}

// Enqueue stores the job (PostgreSQL is the source of truth) and signals workers.
// Each user may have at most two active jobs, so no one can monopolise them.
func (a *App) Enqueue(ctx context.Context, j NewJob) (int64, error) {
	files, err := json.Marshal(j.Files)
	if err != nil {
		return 0, err
	}
	var id int64
	err = a.InTx(ctx, func(tx *sql.Tx) error {
		var enabled bool
		if err := tx.QueryRowContext(ctx, "SELECT coalesce((SELECT enabled FROM language_settings WHERE language_id=$1), true)", j.Language).Scan(&enabled); err != nil {
			return err
		}
		if !enabled {
			return ErrDisabled
		}
		if _, err := tx.ExecContext(ctx, "SELECT 1 FROM users WHERE id=$1 FOR UPDATE", j.UserID); err != nil {
			return err
		}
		if j.Key != "" {
			err := tx.QueryRowContext(ctx, "SELECT id FROM execution_jobs WHERE user_id=$1 AND idempotency_key=$2", j.UserID, j.Key).Scan(&id)
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		var active int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM execution_jobs WHERE user_id=$1 AND status IN ('queued','running')", j.UserID).Scan(&active); err != nil {
			return err
		}
		if active >= 2 {
			return ErrBusy
		}
		var challenge, key any
		if j.ChallengeID != 0 {
			challenge = j.ChallengeID
		}
		if j.Key != "" {
			key = j.Key
		}
		return tx.QueryRowContext(ctx, `INSERT INTO execution_jobs (user_id,kind,language,challenge_id,files,stdin,idempotency_key)
			VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`, j.UserID, j.Kind, j.Language, challenge, files, j.Stdin, key).Scan(&id)
	})
	if err != nil {
		return 0, err
	}
	// If this push fails the worker's sweeper re-queues the job.
	if _, err := a.Redis.Do(ctx, "LPUSH", Queue, strconv.FormatInt(id, 10)); err != nil {
		slog.Warn("queue push failed", "job", id, "err", err)
	}
	return id, nil
}

// Process claims and runs one job. Claiming is atomic, so duplicates are no-ops.
func (a *App) Process(ctx context.Context, id int64) error {
	var (
		user, challenge   int64
		kind, lang, stdin string
		files             []byte
	)
	err := a.DB.QueryRowContext(ctx, `UPDATE execution_jobs SET status='running', started_at=now() WHERE id=$1 AND status='queued'
		RETURNING user_id, kind, language, coalesce(challenge_id,0), files, stdin`, id).Scan(&user, &kind, &lang, &challenge, &files, &stdin)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	} else if err != nil {
		return err
	}

	jctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	go func() { // honour cancellation requests
		for {
			select {
			case <-jctx.Done():
				return
			case <-time.After(500 * time.Millisecond):
			}
			var status string
			if a.DB.QueryRowContext(jctx, "SELECT status FROM execution_jobs WHERE id=$1", id).Scan(&status) == nil && status == "cancelled" {
				cancel()
				return
			}
		}
	}()

	req := judge.Request{Kind: kind, Language: lang, Stdin: stdin, TimeLimit: 5 * time.Second}
	out, runErr := func() (judge.Outcome, error) {
		if err := json.Unmarshal(files, &req.Files); err != nil {
			return judge.Outcome{}, err
		}
		if kind == "submit" {
			var ms int
			if err := a.DB.QueryRowContext(jctx, "SELECT checker, time_limit_ms FROM challenges WHERE id=$1", challenge).Scan(&req.Checker, &ms); err != nil {
				return judge.Outcome{}, err
			}
			req.TimeLimit = time.Duration(ms) * time.Millisecond
			rows, err := a.DB.QueryContext(jctx, "SELECT input, expected, hidden FROM challenge_test_cases WHERE challenge_id=$1 ORDER BY position", challenge)
			if err != nil {
				return judge.Outcome{}, err
			}
			defer rows.Close()
			for rows.Next() {
				var t judge.Test
				if err := rows.Scan(&t.Input, &t.Expected, &t.Hidden); err != nil {
					return judge.Outcome{}, err
				}
				req.Tests = append(req.Tests, t)
			}
			if len(req.Tests) == 0 {
				return judge.Outcome{}, errors.New("challenge has no tests")
			}
		}
		return judge.Execute(jctx, req)
	}()

	status := "completed"
	switch {
	case errors.Is(runErr, context.Canceled):
		status = "cancelled" // the row is already marked, so nothing is updated
	case runErr != nil:
		slog.Error("execution failed", "job", id, "err", runErr)
		status, out = "failed", judge.Outcome{Verdict: "infrastructure_error", Diagnostics: []language.Diagnostic{}}
	case out.Verdict == "time_limit_exceeded":
		status = "timed_out"
	}
	result, err := json.Marshal(out)
	if err != nil {
		return err
	}
	// Grade, record and reward atomically.
	return a.InTx(ctx, func(tx *sql.Tx) error {
		r, err := tx.ExecContext(ctx, "UPDATE execution_jobs SET status=$2, result=$3, finished_at=now() WHERE id=$1 AND status='running'", id, status, result)
		if err != nil {
			return err
		}
		if n, _ := r.RowsAffected(); n == 0 || runErr != nil {
			return nil // cancelled, or our fault: record no attempt
		}
		if kind == "run" && out.Verdict == "completed" {
			return unlock(ctx, tx, user, "first_program")
		}
		if kind != "submit" {
			return nil
		}
		// Serialise a user's rewards so achievement counts are consistent.
		if _, err := tx.ExecContext(ctx, "SELECT 1 FROM users WHERE id=$1 FOR UPDATE", user); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO submissions (job_id,user_id,challenge_id,language,verdict,passed,total)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`, id, user, challenge, lang, out.Verdict, out.Passed, out.Total); err != nil {
			return err
		}
		if out.Verdict == "accepted" {
			return reward(ctx, tx, user, challenge, lang)
		}
		return nil
	})
}

// Sweep re-queues lost jobs and fails ones abandoned by a dead worker.
func (a *App) Sweep(ctx context.Context) error {
	if _, err := a.DB.ExecContext(ctx, `UPDATE execution_jobs SET status='failed', finished_at=now()
		WHERE status='running' AND started_at < now() - interval '4 minutes'`); err != nil {
		return err
	}
	rows, err := a.DB.QueryContext(ctx, "SELECT id FROM execution_jobs WHERE status='queued' AND created_at < now() - interval '1 minute' ORDER BY id LIMIT 100")
	if err != nil {
		return err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, strconv.FormatInt(id, 10))
	}
	for _, id := range ids {
		if _, err := a.Redis.Do(ctx, "LPUSH", Queue, id); err != nil {
			return err
		}
	}
	return rows.Err()
}
