package httpapi

import (
	"database/sql"
	"net/http"
	"strings"
	"time"
)

// standings: points for each challenge solved in the window; ties go to the
// lower penalty (minutes to solve, plus 10 per earlier wrong attempt). Times are
// when the server received the code.
const standings = `WITH attempts AS (
	SELECT p.user_id, cc.challenge_id, j.created_at AS at, s.verdict FROM competition_participants p
	JOIN competitions k ON k.id=p.competition_id JOIN competition_challenges cc ON cc.competition_id=k.id
	JOIN submissions s ON s.user_id=p.user_id AND s.challenge_id=cc.challenge_id
	JOIN execution_jobs j ON j.id=s.job_id AND j.created_at>=k.starts_at AND j.created_at<k.ends_at WHERE k.id=$1),
solves AS (SELECT user_id, challenge_id, min(at) AS at FROM attempts WHERE verdict='accepted' GROUP BY user_id, challenge_id),
scored AS (SELECT v.user_id, ch.xp AS points, floor(extract(epoch FROM v.at-k.starts_at)/60)::int + 10*(SELECT count(*)::int FROM attempts a
	WHERE a.user_id=v.user_id AND a.challenge_id=v.challenge_id AND a.at<v.at AND a.verdict<>'accepted') AS penalty
	FROM solves v JOIN challenges ch ON ch.id=v.challenge_id JOIN competitions k ON k.id=$1)
SELECT u.name, coalesce(sum(x.points),0)::int AS score, coalesce(sum(x.penalty),0)::int AS penalty, count(x.points)::int AS solved
FROM competition_participants p JOIN users u ON u.id=p.user_id LEFT JOIN scored x ON x.user_id=p.user_id
WHERE p.competition_id=$1 GROUP BY u.id ORDER BY score DESC, penalty, u.id LIMIT 200`

func (s *server) competitionRoutes(auth authed) {
	auth("GET /api/v1/competitions", func(r *http.Request, u user) (any, error) {
		return s.rowsAsMaps(r.Context(), `SELECT k.id, k.title, k.starts_at AS "startsAt", k.ends_at AS "endsAt",
			EXISTS(SELECT 1 FROM competition_participants p WHERE p.competition_id=k.id AND p.user_id=$1) AS joined
			FROM competitions k ORDER BY k.starts_at DESC LIMIT 50`, u.ID)
	})
	auth("GET /api/v1/competitions/{id}", func(r *http.Request, u user) (any, error) {
		id := atoi(r.PathValue("id"))
		var title, description string
		var starts, ends time.Time
		var joined bool
		err := s.DB.QueryRowContext(r.Context(), `SELECT title,description,starts_at,ends_at,
			EXISTS(SELECT 1 FROM competition_participants p WHERE p.competition_id=$1 AND p.user_id=$2) FROM competitions WHERE id=$1`, id, u.ID).
			Scan(&title, &description, &starts, &ends, &joined)
		if err != nil {
			return nil, err
		}
		challenges := []map[string]any{}
		if !time.Now().Before(starts) { // not even titles before the start
			challenges, err = s.rowsAsMaps(r.Context(), `SELECT c.slug,c.title,c.xp FROM competition_challenges cc
				JOIN challenges c ON c.id=cc.challenge_id WHERE cc.competition_id=$1 AND c.release_at<=now() ORDER BY c.position, c.id`, id)
			if err != nil {
				return nil, err
			}
		}
		board, err := s.rowsAsMaps(r.Context(), standings, id)
		now := time.Now()
		return map[string]any{"title": title, "description": description, "startsAt": starts, "endsAt": ends, "joined": joined,
			"state":      map[bool]string{true: "upcoming", false: map[bool]string{true: "running", false: "finished"}[now.Before(ends)]}[now.Before(starts)],
			"challenges": challenges, "standings": board}, err
	})
	auth("POST /api/v1/competitions/{id}/join", func(r *http.Request, u user) (any, error) {
		res, err := s.DB.ExecContext(r.Context(), `INSERT INTO competition_participants SELECT id,$2 FROM competitions WHERE id=$1 AND ends_at>now()
			ON CONFLICT DO NOTHING`, atoi(r.PathValue("id")), u.ID)
		if err != nil {
			return nil, err
		}
		n, _ := res.RowsAffected()
		return map[string]bool{"joined": n == 1}, nil
	})
}

// visibleChallenge resolves a slug, hiding unreleased challenges from non-admins.
func (s *server) visibleChallenge(r *http.Request, u user) (id int64, err error) {
	err = s.DB.QueryRowContext(r.Context(), "SELECT id FROM challenges WHERE slug=$1 AND (release_at<=now() OR $2::boolean)",
		r.PathValue("slug"), u.Role == "admin").Scan(&id)
	return id, err
}

// Discussions can contain solutions, so only people who solved a challenge see them.
func (s *server) discussionAccess(r *http.Request, u user, challenge int64) error {
	var ok bool
	err := s.DB.QueryRowContext(r.Context(), `SELECT $3::boolean OR EXISTS(SELECT 1 FROM submissions
		WHERE challenge_id=$1 AND user_id=$2 AND verdict='accepted')`, challenge, u.ID, u.Role == "admin").Scan(&ok)
	if err == nil && !ok {
		err = apiError{403, "locked", "Solve this challenge to join its discussion."}
	}
	return err
}

func (s *server) communityRoutes(auth authed) {
	auth("GET /api/v1/challenges/{slug}/comments", func(r *http.Request, u user) (any, error) {
		id, err := s.visibleChallenge(r, u)
		if err != nil {
			return nil, err
		}
		if err := s.discussionAccess(r, u, id); err != nil {
			return nil, err
		}
		return s.rowsAsMaps(r.Context(), `SELECT m.id, m.body, a.name AS author, m.created_at AS "createdAt" FROM comments m
			JOIN users a ON a.id=m.user_id WHERE m.challenge_id=$1 AND NOT m.hidden ORDER BY m.id LIMIT 200`, id)
	})
	auth("POST /api/v1/challenges/{slug}/comments", func(r *http.Request, u user) (any, error) {
		id, err := s.visibleChallenge(r, u)
		if err != nil {
			return nil, err
		}
		if err := s.discussionAccess(r, u, id); err != nil {
			return nil, err
		}
		var in struct {
			Body string `json:"body"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		in.Body = strings.TrimSpace(in.Body)
		if in.Body == "" || len(in.Body) > 2000 {
			return nil, bad("Write up to 2000 characters.")
		}
		if err := s.limit(r.Context(), "comment:"+u.Email, 5, time.Minute); err != nil {
			return nil, err
		}
		_, err = s.DB.ExecContext(r.Context(), "INSERT INTO comments (challenge_id,user_id,body) VALUES ($1,$2,$3)", id, u.ID, in.Body)
		return map[string]bool{"ok": true}, err
	})
	auth("POST /api/v1/comments/{id}/report", func(r *http.Request, u user) (any, error) {
		var challenge int64
		id := atoi(r.PathValue("id"))
		if err := s.DB.QueryRowContext(r.Context(), "SELECT challenge_id FROM comments WHERE id=$1", id).Scan(&challenge); err != nil {
			return nil, err
		}
		if err := s.discussionAccess(r, u, challenge); err != nil {
			return nil, sql.ErrNoRows
		}
		_, err := s.DB.ExecContext(r.Context(), "INSERT INTO comment_reports VALUES ($1,$2) ON CONFLICT DO NOTHING", id, u.ID)
		return map[string]bool{"ok": true}, err
	})
}
