package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"time"

	"goforge/internal/app"
	"goforge/internal/language"
)

type authed = func(string, func(*http.Request, user) (any, error))

type codeRequest struct {
	Language string          `json:"language"`
	Files    []language.File `json:"files"`
	Stdin    string          `json:"stdin"`
	Key      string          `json:"idempotencyKey"`
}

// enqueue validates a request. Limits and commands are never client-controlled.
func (s *server) enqueue(r *http.Request, u user, kind string, challenge int64) (any, error) {
	var in codeRequest
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	a, ok := language.Get(in.Language)
	if !ok {
		return nil, bad("Unknown language.")
	}
	if err := language.Validate(a, in.Files); err != nil {
		return nil, bad(err.Error())
	}
	if len(in.Stdin) > 16<<10 || len(in.Key) > 64 {
		return nil, bad("Input is too large.")
	}
	if kind == "format" && (a.Format() == nil || len(in.Files) != 1) {
		return nil, bad("Formatting is not available for this request.")
	}
	if err := s.limit(r.Context(), "exec:"+strconv.FormatInt(u.ID, 10), 30, time.Minute); err != nil {
		return nil, err
	}
	id, err := s.Enqueue(r.Context(), app.NewJob{UserID: u.ID, Kind: kind, Language: in.Language, ChallengeID: challenge, Files: in.Files, Stdin: in.Stdin, Key: in.Key})
	return map[string]int64{"jobId": id}, err
}

// rowsAsMaps turns a query into JSON-ready objects keyed by column name.
func (s *server) rowsAsMaps(ctx context.Context, q string, args ...any) ([]map[string]any, error) {
	rows, err := s.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for rows.Next() {
		vals, ptrs := make([]any, len(cols)), make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		m := map[string]any{}
		for i, c := range cols {
			if b, ok := vals[i].([]byte); ok {
				m[c] = string(b)
			} else {
				m[c] = vals[i]
			}
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *server) routes(h func(string, handler), auth authed) {
	s.learningRoutes(auth)
	h("GET /api/v1/languages", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		off, err := s.rowsAsMaps(r.Context(), "SELECT language_id FROM language_settings WHERE NOT enabled")
		if err != nil {
			return nil, err
		}
		list := []language.Info{}
		for _, a := range language.All() {
			info := a.Info()
			if !slices.ContainsFunc(off, func(m map[string]any) bool { return m["language_id"] == info.ID }) {
				list = append(list, info)
			}
		}
		return list, nil
	})
	auth("POST /api/v1/code/run", func(r *http.Request, u user) (any, error) { return s.enqueue(r, u, "run", 0) })
	auth("POST /api/v1/code/format", func(r *http.Request, u user) (any, error) { return s.enqueue(r, u, "format", 0) })

	auth("GET /api/v1/executions/{id}", func(r *http.Request, u user) (any, error) {
		var status, kind string
		var result []byte
		// Scoped to the owner: another user's job is indistinguishable from none.
		err := s.DB.QueryRowContext(r.Context(), "SELECT status,kind,result FROM execution_jobs WHERE id=$1 AND user_id=$2",
			atoi(r.PathValue("id")), u.ID).Scan(&status, &kind, &result)
		return map[string]any{"status": status, "kind": kind, "result": json.RawMessage(orNull(result))}, err
	})
	auth("POST /api/v1/executions/{id}/cancel", func(r *http.Request, u user) (any, error) {
		res, err := s.DB.ExecContext(r.Context(), `UPDATE execution_jobs SET status='cancelled', finished_at=now()
			WHERE id=$1 AND user_id=$2 AND status IN ('queued','running')`, atoi(r.PathValue("id")), u.ID)
		if err != nil {
			return nil, err
		}
		n, _ := res.RowsAffected()
		return map[string]bool{"cancelled": n == 1}, nil
	})

	auth("GET /api/v1/challenges", func(r *http.Request, u user) (any, error) {
		return s.rowsAsMaps(r.Context(), `SELECT slug,title,difficulty,category,xp,
			EXISTS(SELECT 1 FROM submissions x WHERE x.challenge_id=c.id AND x.user_id=$1 AND x.verdict='accepted') AS solved
			FROM challenges c WHERE release_at<=now() OR $2::boolean ORDER BY position, id`, u.ID, u.Role == "admin")
	})
	auth("GET /api/v1/challenges/{slug}", func(r *http.Request, u user) (any, error) {
		var id int64
		var slug, title, difficulty, category string
		var xp int
		var body []byte
		err := s.DB.QueryRowContext(r.Context(), "SELECT id,slug,title,difficulty,category,xp,body FROM challenges WHERE slug=$1 AND (release_at<=now() OR $2::boolean)", r.PathValue("slug"), u.Role == "admin").
			Scan(&id, &slug, &title, &difficulty, &category, &xp, &body)
		if err != nil {
			return nil, err
		}
		examples, err := s.rowsAsMaps(r.Context(), "SELECT input,expected FROM challenge_test_cases WHERE challenge_id=$1 AND NOT hidden ORDER BY position", id)
		return map[string]any{"slug": slug, "title": title, "difficulty": difficulty, "category": category, "xp": xp,
			"body": json.RawMessage(body), "examples": examples}, err
	})
	auth("POST /api/v1/challenges/{slug}/submit", func(r *http.Request, u user) (any, error) {
		id, err := s.visibleChallenge(r, u)
		if err != nil {
			return nil, err
		}
		return s.enqueue(r, u, "submit", id)
	})
	auth("GET /api/v1/challenges/{slug}/submissions", func(r *http.Request, u user) (any, error) {
		id, err := s.visibleChallenge(r, u)
		if err != nil {
			return nil, err
		}
		return s.rowsAsMaps(r.Context(), `SELECT id,language,verdict,passed,total,created_at AS "createdAt" FROM submissions
			WHERE user_id=$1 AND challenge_id=$2 ORDER BY id DESC LIMIT 20`, u.ID, id)
	})

	auth("GET /api/v1/student/dashboard", func(r *http.Request, u user) (any, error) {
		ctx := r.Context()
		var xp, solved, total, attempts, accepted int
		err := s.DB.QueryRowContext(ctx, `SELECT coalesce((SELECT sum(amount) FROM xp_transactions WHERE user_id=$1),0),
			(SELECT count(DISTINCT challenge_id) FROM submissions WHERE user_id=$1 AND verdict='accepted'),
			(SELECT count(*) FROM challenges WHERE release_at<=now()),
			(SELECT count(*) FROM submissions WHERE user_id=$1),
			(SELECT count(*) FROM submissions WHERE user_id=$1 AND verdict='accepted')`, u.ID).Scan(&xp, &solved, &total, &attempts, &accepted)
		if err != nil {
			return nil, err
		}
		days, err := app.ActiveDays(ctx, s.DB, u.ID)
		if err != nil {
			return nil, err
		}
		current, longest := app.Streaks(days, time.Now())
		recent, err := s.rowsAsMaps(ctx, `SELECT s.id,c.slug,c.title,s.language,s.verdict FROM submissions s
			JOIN challenges c ON c.id=s.challenge_id WHERE s.user_id=$1 ORDER BY s.id DESC LIMIT 8`, u.ID)
		if err != nil {
			return nil, err
		}
		byLang, err := s.rowsAsMaps(ctx, "SELECT language, sum(amount)::int AS xp FROM xp_transactions WHERE user_id=$1 GROUP BY language ORDER BY xp DESC", u.ID)
		if err != nil {
			return nil, err
		}
		earned, err := s.rowsAsMaps(ctx, "SELECT achievement FROM user_achievements WHERE user_id=$1", u.ID)
		if err != nil {
			return nil, err
		}
		badges := []map[string]any{}
		for _, a := range app.Achievements {
			badges = append(badges, map[string]any{"id": a.ID, "name": a.Name, "description": a.Description,
				"earned": slices.ContainsFunc(earned, func(m map[string]any) bool { return m["achievement"] == a.ID })})
		}
		// Explainable recommendation: the easiest challenge not yet solved.
		next, err := s.rowsAsMaps(ctx, `SELECT slug,title,difficulty,category FROM challenges c WHERE release_at<=now() AND NOT EXISTS
			(SELECT 1 FROM submissions x WHERE x.challenge_id=c.id AND x.user_id=$1 AND x.verdict='accepted') ORDER BY position LIMIT 1`, u.ID)
		if err != nil {
			return nil, err
		}
		courses, err := s.rowsAsMaps(ctx, `SELECT c.slug, c.title, count(l.id)::int AS lessons, count(p.lesson_id)::int AS completed
			FROM courses c JOIN lessons l ON l.course_id=c.id LEFT JOIN lesson_progress p ON p.lesson_id=l.id AND p.user_id=$1
			WHERE EXISTS(SELECT 1 FROM quiz_attempts q JOIN lessons ql ON ql.id=q.lesson_id WHERE ql.course_id=c.id AND q.user_id=$1)
			GROUP BY c.id ORDER BY c.position`, u.ID)
		if err != nil {
			return nil, err
		}
		level, name, nextXP := app.Level(xp)
		return map[string]any{"xp": xp, "level": level, "levelName": name, "nextLevelXp": nextXP, "solved": solved, "totalChallenges": total,
			"attempts": attempts, "accepted": accepted, "currentStreak": current, "longestStreak": longest,
			"courses": courses, "recent": recent, "languageXp": byLang, "achievements": badges, "next": next}, nil
	})

	auth("GET /api/v1/leaderboard", func(r *http.Request, _ user) (any, error) {
		return s.rowsAsMaps(r.Context(), `SELECT u.name, sum(x.amount)::int AS xp, (count(*) FILTER (WHERE x.source_type='challenge'))::int AS solved FROM xp_transactions x
			JOIN users u ON u.id=x.user_id WHERE u.show_on_leaderboard GROUP BY u.id ORDER BY xp DESC, u.id LIMIT 50`)
	})

	auth("GET /api/v1/admin/analytics", func(r *http.Request, u user) (any, error) {
		if u.Role != "admin" {
			return nil, apiError{403, "forbidden", "Administrators only."}
		}
		return s.rowsAsMaps(r.Context(), `SELECT language, count(*)::int AS executions,
			(count(*) FILTER (WHERE status='completed'))::int AS completed, (count(*) FILTER (WHERE status='failed'))::int AS failed
			FROM execution_jobs GROUP BY language ORDER BY executions DESC`)
	})
	auth("PATCH /api/v1/admin/languages/{id}", func(r *http.Request, u user) (any, error) {
		if u.Role != "admin" {
			return nil, apiError{403, "forbidden", "Administrators only."}
		}
		var in struct {
			Enabled bool `json:"enabled"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		id := r.PathValue("id")
		if _, ok := language.Get(id); !ok {
			return nil, errNotFound
		}
		if _, err := s.DB.ExecContext(r.Context(), `INSERT INTO language_settings VALUES ($1,$2)
			ON CONFLICT (language_id) DO UPDATE SET enabled=EXCLUDED.enabled`, id, in.Enabled); err != nil {
			return nil, err
		}
		_, err := s.DB.ExecContext(r.Context(), "INSERT INTO audit_logs (user_id,action,detail) VALUES ($1,'language.toggle',$2)",
			u.ID, id+"="+strconv.FormatBool(in.Enabled))
		return in, err
	})
}

func atoi(s string) int64 { n, _ := strconv.ParseInt(s, 10, 64); return n }

func orNull(b []byte) []byte {
	if len(b) == 0 {
		return []byte("null")
	}
	return b
}
