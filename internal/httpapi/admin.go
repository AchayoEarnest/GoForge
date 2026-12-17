package httpapi

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"goforge/internal/app"
	"goforge/internal/language"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+){0,8}$`)

type newChallenge struct {
	Slug       string         `json:"slug"`
	Title      string         `json:"title"`
	Difficulty string         `json:"difficulty"`
	Category   string         `json:"category"`
	XP         int            `json:"xp"`
	Checker    string         `json:"checker"`
	Statement  string         `json:"statement"`
	InputSpec  string         `json:"inputSpec"`
	OutputSpec string         `json:"outputSpec"`
	Hints      []string       `json:"hints"`
	ReleaseAt  *time.Time     `json:"releaseAt"`
	Tests      []app.SeedTest `json:"tests"`
}

func (c *newChallenge) validate() error {
	c.Title, c.Category, c.Statement = strings.TrimSpace(c.Title), strings.TrimSpace(c.Category), strings.TrimSpace(c.Statement)
	public, hidden := 0, 0
	for _, t := range c.Tests {
		if len(t.Input) > 16<<10 || len(t.Expected) > 16<<10 {
			return bad("A test case is too large.")
		}
		if t.Hidden {
			hidden++
		} else {
			public++
		}
	}
	switch {
	case !slugPattern.MatchString(c.Slug) || len(c.Slug) > 60:
		return bad("The slug may use lower-case letters, digits and hyphens.")
	case c.Title == "" || len(c.Title) > 100 || c.Category == "" || len(c.Category) > 50 || c.Statement == "":
		return bad("Title, category and statement are required.")
	case !slices.Contains([]string{"beginner", "easy", "intermediate", "advanced", "expert"}, c.Difficulty):
		return bad("Unknown difficulty.")
	case c.XP < 1 || c.XP > 500 || !slices.Contains([]string{"lines", "float"}, c.Checker):
		return bad("XP must be 1 to 500 and the checker lines or float.")
	case public < 1 || hidden < 1 || len(c.Tests) > 20:
		return bad("Provide up to 20 tests with at least one public and one hidden.")
	}
	return nil
}

func (s *server) adminRoutes(auth authed) {
	admin := func(pattern string, f func(*http.Request, user) (any, error)) {
		auth(pattern, func(r *http.Request, u user) (any, error) {
			if u.Role != "admin" {
				return nil, apiError{403, "forbidden", "Administrators only."}
			}
			return f(r, u)
		})
	}
	audit := func(r *http.Request, u user, action, detail string) error {
		_, err := s.DB.ExecContext(r.Context(), "INSERT INTO audit_logs (user_id,action,detail) VALUES ($1,$2,$3)", u.ID, action, detail)
		return err
	}
	admin("GET /api/v1/admin/overview", func(r *http.Request, u user) (any, error) {
		counts, err := s.rowsAsMaps(r.Context(), `SELECT (SELECT count(*)::int FROM users) AS users,
			(SELECT count(*)::int FROM users WHERE created_at>now()-interval '30 days') AS "newUsers30d",
			(SELECT count(DISTINCT user_id)::int FROM execution_jobs WHERE created_at>now()-interval '1 day') AS "activeToday",
			(SELECT count(DISTINCT user_id)::int FROM execution_jobs WHERE created_at>now()-interval '30 days') AS "active30d",
			(SELECT count(*)::int FROM execution_jobs) AS executions, (SELECT count(*)::int FROM submissions) AS submissions`)
		if err != nil {
			return nil, err
		}
		hardest, err := s.rowsAsMaps(r.Context(), `SELECT c.title, count(*)::int AS attempts,
			round(100.0*count(*) FILTER (WHERE s.verdict='accepted')/count(*))::int AS "passRate"
			FROM submissions s JOIN challenges c ON c.id=s.challenge_id GROUP BY c.id ORDER BY "passRate", attempts DESC LIMIT 10`)
		if err != nil {
			return nil, err
		}
		off, err := s.rowsAsMaps(r.Context(), "SELECT language_id FROM language_settings WHERE NOT enabled")
		if err != nil {
			return nil, err
		}
		languages := []map[string]any{}
		for _, a := range language.All() {
			id := a.Info().ID
			languages = append(languages, map[string]any{"id": id, "name": a.Info().Name,
				"enabled": !slices.ContainsFunc(off, func(m map[string]any) bool { return m["language_id"] == id })})
		}
		reports, err := s.rowsAsMaps(r.Context(), `SELECT m.id, m.body, a.name AS author, count(*)::int AS reports FROM comment_reports p
			JOIN comments m ON m.id=p.comment_id JOIN users a ON a.id=m.user_id WHERE NOT m.hidden GROUP BY m.id, a.name ORDER BY reports DESC`)
		if err != nil {
			return nil, err
		}
		workers, err := s.Redis.Do(r.Context(), "KEYS", "gf:worker:*")
		list, _ := workers.([]any)
		return map[string]any{"counts": counts[0], "hardest": hardest, "languages": languages, "reports": reports, "workers": len(list)}, err
	})
	admin("POST /api/v1/admin/comments/{id}/hide", func(r *http.Request, u user) (any, error) {
		if _, err := s.DB.ExecContext(r.Context(), "UPDATE comments SET hidden=true WHERE id=$1", atoi(r.PathValue("id"))); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, audit(r, u, "comment.hide", r.PathValue("id"))
	})
	admin("POST /api/v1/admin/challenges", func(r *http.Request, u user) (any, error) {
		var in newChallenge
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		if err := in.validate(); err != nil {
			return nil, err
		}
		seeds, err := app.SeedChallenges()
		if err != nil {
			return nil, err
		}
		var base struct {
			Starters map[string]string `json:"starters"`
		}
		if err := json.Unmarshal(seeds[0].Body, &base); err != nil {
			return nil, err
		}
		body, err := json.Marshal(map[string]any{"statement": in.Statement, "inputSpec": in.InputSpec, "outputSpec": in.OutputSpec,
			"hints": append([]string{}, in.Hints...), "starters": base.Starters})
		if err != nil {
			return nil, err
		}
		release := time.Now()
		if in.ReleaseAt != nil {
			release = *in.ReleaseAt
		}
		err = s.InTx(r.Context(), func(tx *sql.Tx) error {
			var id int64
			err := tx.QueryRowContext(r.Context(), `INSERT INTO challenges (slug,title,difficulty,category,xp,body,checker,position,release_at)
				VALUES ($1,$2,$3,$4,$5,$6,$7,1000,$8) ON CONFLICT (slug) DO NOTHING RETURNING id`,
				in.Slug, in.Title, in.Difficulty, in.Category, in.XP, body, in.Checker, release).Scan(&id)
			if err == sql.ErrNoRows {
				return bad("That slug is already used.")
			} else if err != nil {
				return err
			}
			for i, t := range in.Tests {
				if _, err := tx.ExecContext(r.Context(), "INSERT INTO challenge_test_cases VALUES ($1,$2,$3,$4,$5)", id, i, t.Input, t.Expected, t.Hidden); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		return map[string]string{"slug": in.Slug}, audit(r, u, "challenge.create", in.Slug)
	})
	admin("POST /api/v1/admin/competitions", func(r *http.Request, u user) (any, error) {
		var in struct {
			Title       string    `json:"title"`
			Description string    `json:"description"`
			StartsAt    time.Time `json:"startsAt"`
			EndsAt      time.Time `json:"endsAt"`
			Challenges  []string  `json:"challenges"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		title, err := cleanName(in.Title)
		if err != nil {
			return nil, err
		}
		if !in.EndsAt.After(in.StartsAt) || !in.EndsAt.After(time.Now()) || len(in.Challenges) < 1 || len(in.Challenges) > 20 {
			return nil, bad("Choose 1 to 20 challenges and an end after both now and the start.")
		}
		var id int64
		err = s.InTx(r.Context(), func(tx *sql.Tx) error {
			err := tx.QueryRowContext(r.Context(), "INSERT INTO competitions (title,description,starts_at,ends_at) VALUES ($1,$2,$3,$4) RETURNING id",
				title, in.Description, in.StartsAt, in.EndsAt).Scan(&id)
			if err != nil {
				return err
			}
			for _, slug := range in.Challenges {
				res, err := tx.ExecContext(r.Context(), "INSERT INTO competition_challenges SELECT $1,id FROM challenges WHERE slug=$2 ON CONFLICT DO NOTHING", id, slug)
				if err != nil {
					return err
				}
				if n, _ := res.RowsAffected(); n != 1 {
					return bad("Unknown or repeated challenge: " + slug)
				}
			}
			_, err = tx.ExecContext(r.Context(), "INSERT INTO notifications (user_id,message,link) SELECT id,$1,$2 FROM users",
				"New competition: "+title, "/competitions/"+strconv.FormatInt(id, 10))
			return err
		})
		if err != nil {
			return nil, err
		}
		return map[string]int64{"id": id}, audit(r, u, "competition.create", title)
	})
}
