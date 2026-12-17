// Package app holds the domain logic shared by the API and the worker.
package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"
	"time"

	"goforge/database"
	_ "goforge/internal/pgwire"
	"goforge/internal/redis"
)

const Queue = "gf:jobs"

type App struct {
	DB    *sql.DB
	Redis redis.Client
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func Env(k, d string) string { return env(k, d) }

// Open connects to PostgreSQL and Redis, waiting briefly for them to start.
func Open(ctx context.Context) (*App, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	db, err := sql.Open("pgwire", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(20)
	db.SetConnMaxLifetime(30 * time.Minute)
	a := &App{DB: db, Redis: redis.Client{Addr: env("REDIS_ADDR", "127.0.0.1:6379")}}
	for i := 0; ; i++ {
		if err = db.PingContext(ctx); err == nil {
			// database/sql cannot ping this driver without a query.
			_, err = db.ExecContext(ctx, "SELECT 1")
		}
		if err == nil {
			_, err = a.Redis.Do(ctx, "PING")
		}
		if err == nil {
			return a, nil
		}
		if i == 30 {
			return nil, err
		}
		time.Sleep(time.Second)
	}
}

// InTx commits when fn succeeds and rolls back otherwise.
func (a *App) InTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := a.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Migrate applies each pending migration once, under an advisory lock.
func (a *App) Migrate(ctx context.Context) error {
	names, err := fs.Glob(database.FS, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)
	return a.InTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(727001)"); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY)"); err != nil {
			return err
		}
		for _, n := range names {
			var done bool
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE name=$1)", n).Scan(&done); err != nil {
				return err
			}
			if done {
				continue
			}
			b, err := database.FS.ReadFile(n)
			if err != nil {
				return err
			}
			// The extended protocol takes one statement at a time. Migrations
			// therefore must not contain ';' inside a statement or comment.
			for _, stmt := range strings.Split(string(b), ";") {
				if strings.TrimSpace(stmt) == "" {
					continue
				}
				if _, err := tx.ExecContext(ctx, stmt); err != nil {
					return fmt.Errorf("%s: %w", n, err)
				}
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations VALUES ($1)", n); err != nil {
				return err
			}
		}
		return nil
	})
}

type SeedTest struct {
	Input    string `json:"input"`
	Expected string `json:"expected"`
	Hidden   bool   `json:"hidden"`
}

type SeedChallenge struct {
	Slug       string            `json:"slug"`
	Title      string            `json:"title"`
	Difficulty string            `json:"difficulty"`
	Category   string            `json:"category"`
	XP         int               `json:"xp"`
	Checker    string            `json:"checker"`
	Body       json.RawMessage   `json:"body"`
	Tests      []SeedTest        `json:"tests"`
	Solutions  map[string]string `json:"solutions"`
}

func SeedChallenges() ([]SeedChallenge, error) {
	b, err := database.FS.ReadFile("seeds/challenges.json")
	if err != nil {
		return nil, err
	}
	var c []SeedChallenge
	return c, json.Unmarshal(b, &c)
}

// Seed upserts challenge and course content. Reference solutions stay out of the database.
func (a *App) Seed(ctx context.Context) error {
	list, err := SeedChallenges()
	if err != nil {
		return err
	}
	return a.InTx(ctx, func(tx *sql.Tx) error {
		for pos, c := range list {
			var id int64
			err := tx.QueryRowContext(ctx, `INSERT INTO challenges (slug,title,difficulty,category,xp,body,checker,position)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT (slug) DO UPDATE SET title=EXCLUDED.title, difficulty=EXCLUDED.difficulty,
				category=EXCLUDED.category, xp=EXCLUDED.xp, body=EXCLUDED.body, checker=EXCLUDED.checker, position=EXCLUDED.position RETURNING id`,
				c.Slug, c.Title, c.Difficulty, c.Category, c.XP, []byte(c.Body), c.Checker, pos).Scan(&id)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "DELETE FROM challenge_test_cases WHERE challenge_id=$1", id); err != nil {
				return err
			}
			for i, t := range c.Tests {
				if _, err := tx.ExecContext(ctx, "INSERT INTO challenge_test_cases VALUES ($1,$2,$3,$4,$5)", id, i, t.Input, t.Expected, t.Hidden); err != nil {
					return err
				}
			}
		}
		return seedCourses(ctx, tx)
	})
}
