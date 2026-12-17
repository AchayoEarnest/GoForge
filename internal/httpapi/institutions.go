package httpapi

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"goforge/internal/app"
)

var errForbidden = apiError{403, "forbidden", "You do not have permission to do that."}

type classRole struct {
	id, org int64
	name    string
	manage  bool // the class instructor or an organisation admin
	student bool
}

// classAccess is the single authorisation gate for class data. People with no
// relationship to a class get "not found", so its existence is not revealed.
func (s *server) classAccess(r *http.Request, u user, id int64) (c classRole, err error) {
	c.id = id
	err = s.DB.QueryRowContext(r.Context(), `SELECT c.organization_id, c.name,
		coalesce(m.role='admin' OR (m.role='instructor' AND c.instructor_id=$2), false),
		EXISTS(SELECT 1 FROM class_members x WHERE x.class_id=c.id AND x.user_id=$2)
		FROM classes c LEFT JOIN organization_members m ON m.organization_id=c.organization_id AND m.user_id=$2 WHERE c.id=$1`, id, u.ID).
		Scan(&c.org, &c.name, &c.manage, &c.student)
	if err == nil && !c.manage && !c.student {
		err = sql.ErrNoRows
	}
	return c, err
}

func (s *server) managedClass(r *http.Request, u user) (classRole, error) {
	c, err := s.classAccess(r, u, atoi(r.PathValue("id")))
	if err == nil && !c.manage {
		err = errForbidden
	}
	return c, err
}

func (s *server) orgRole(r *http.Request, u user, org int64) (role string, err error) {
	err = s.DB.QueryRowContext(r.Context(), "SELECT role FROM organization_members WHERE organization_id=$1 AND user_id=$2", org, u.ID).Scan(&role)
	return role, err
}

func cleanName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if len(s) < 1 || len(s) > 100 {
		return "", bad("Enter a name of up to 100 characters.")
	}
	return s, nil
}

type named struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

func (s *server) institutionRoutes(auth authed) {
	auth("GET /api/v1/organizations", func(r *http.Request, u user) (any, error) {
		orgs, err := s.rowsAsMaps(r.Context(), `SELECT o.id, o.name, m.role, CASE WHEN m.role='admin' THEN o.staff_code END AS "staffCode"
			FROM organizations o JOIN organization_members m ON m.organization_id=o.id WHERE m.user_id=$1 ORDER BY o.name`, u.ID)
		if err != nil {
			return nil, err
		}
		classes, err := s.rowsAsMaps(r.Context(), `SELECT c.id, c.name, c.organization_id AS "organizationId", o.name AS organization,
			coalesce(m.role='admin' OR (m.role='instructor' AND c.instructor_id=$1), false) AS manage
			FROM classes c JOIN organizations o ON o.id=c.organization_id
			LEFT JOIN organization_members m ON m.organization_id=c.organization_id AND m.user_id=$1
			WHERE (m.role='admin') OR (m.role='instructor' AND c.instructor_id=$1)
			OR EXISTS(SELECT 1 FROM class_members x WHERE x.class_id=c.id AND x.user_id=$1) ORDER BY c.name`, u.ID)
		return map[string]any{"organizations": orgs, "classes": classes}, err
	})
	auth("POST /api/v1/organizations", func(r *http.Request, u user) (any, error) {
		var in named
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		name, err := cleanName(in.Name)
		if err != nil {
			return nil, err
		}
		var id int64
		err = s.InTx(r.Context(), func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(r.Context(), "SELECT 1 FROM users WHERE id=$1 FOR UPDATE", u.ID); err != nil {
				return err
			}
			var n int
			if err := tx.QueryRowContext(r.Context(), "SELECT count(*) FROM organization_members WHERE user_id=$1 AND role='admin'", u.ID).Scan(&n); err != nil {
				return err
			}
			if n >= 3 {
				return bad("You can administer at most three institutions.")
			}
			if err := tx.QueryRowContext(r.Context(), "INSERT INTO organizations (name,staff_code) VALUES ($1,$2) RETURNING id", name, app.Code(10)).Scan(&id); err != nil {
				return err
			}
			_, err := tx.ExecContext(r.Context(), "INSERT INTO organization_members VALUES ($1,$2,'admin')", id, u.ID)
			return err
		})
		return map[string]int64{"id": id}, err
	})
	// One code box for both: a staff code makes you an instructor, a class code a student.
	auth("POST /api/v1/join", func(r *http.Request, u user) (any, error) {
		var in named
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		if err := s.limit(r.Context(), "join:"+u.Email, 10, time.Minute); err != nil {
			return nil, err
		}
		code := strings.ToUpper(strings.TrimSpace(in.Code))
		return map[string]bool{"ok": true}, s.InTx(r.Context(), func(tx *sql.Tx) error {
			var org, class int64
			err := tx.QueryRowContext(r.Context(), "SELECT id FROM organizations WHERE staff_code=$1", code).Scan(&org)
			if err == nil {
				_, err = tx.ExecContext(r.Context(), `INSERT INTO organization_members VALUES ($1,$2,'instructor')
					ON CONFLICT (organization_id,user_id) DO UPDATE SET role='instructor' WHERE organization_members.role='student'`, org, u.ID)
				return err
			} else if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			err = tx.QueryRowContext(r.Context(), "SELECT id, organization_id FROM classes WHERE join_code=$1", code).Scan(&class, &org)
			if errors.Is(err, sql.ErrNoRows) {
				return bad("That code is not valid.")
			} else if err != nil {
				return err
			}
			if _, err := tx.ExecContext(r.Context(), "INSERT INTO organization_members VALUES ($1,$2,'student') ON CONFLICT DO NOTHING", org, u.ID); err != nil {
				return err
			}
			_, err = tx.ExecContext(r.Context(), "INSERT INTO class_members (class_id,user_id) VALUES ($1,$2) ON CONFLICT DO NOTHING", class, u.ID)
			return err
		})
	})
	auth("POST /api/v1/organizations/{id}/classes", func(r *http.Request, u user) (any, error) {
		org := atoi(r.PathValue("id"))
		role, err := s.orgRole(r, u, org)
		if err != nil {
			return nil, err
		}
		if role == "student" {
			return nil, errForbidden
		}
		var in named
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		name, err := cleanName(in.Name)
		if err != nil {
			return nil, err
		}
		var id int64
		err = s.DB.QueryRowContext(r.Context(), "INSERT INTO classes (organization_id,instructor_id,name,join_code) VALUES ($1,$2,$3,$4) RETURNING id",
			org, u.ID, name, app.Code(8)).Scan(&id)
		return map[string]int64{"id": id}, err
	})

	auth("GET /api/v1/classes/{id}", func(r *http.Request, u user) (any, error) {
		c, err := s.classAccess(r, u, atoi(r.PathValue("id")))
		if err != nil {
			return nil, err
		}
		assignments, err := s.rowsAsMaps(r.Context(), `SELECT a.id, a.title, a.due_at AS "dueAt", ch.slug, ch.title AS challenge,
			EXISTS(SELECT 1 FROM submissions x WHERE x.user_id=$2 AND x.challenge_id=ch.id AND x.verdict='accepted') AS solved
			FROM assignments a JOIN assignment_challenges ac ON ac.assignment_id=a.id JOIN challenges ch ON ch.id=ac.challenge_id
			WHERE a.class_id=$1 ORDER BY a.due_at, a.id, ch.position`, c.id, u.ID)
		if err != nil {
			return nil, err
		}
		// Class leaderboard. Students who opted out stay hidden from each other.
		board, err := s.rowsAsMaps(r.Context(), `SELECT u.name, coalesce(sum(x.amount),0)::int AS xp FROM class_members m
			JOIN users u ON u.id=m.user_id LEFT JOIN xp_transactions x ON x.user_id=u.id
			WHERE m.class_id=$1 AND (u.show_on_leaderboard OR u.id=$2 OR $3::boolean) GROUP BY u.id ORDER BY xp DESC, u.id`, c.id, u.ID, c.manage)
		if err != nil {
			return nil, err
		}
		out := map[string]any{"name": c.name, "manage": c.manage, "assignments": assignments, "leaderboard": board}
		if !c.manage {
			return out, nil
		}
		var code string
		if err := s.DB.QueryRowContext(r.Context(), "SELECT join_code FROM classes WHERE id=$1", c.id).Scan(&code); err != nil {
			return nil, err
		}
		out["joinCode"] = code
		out["students"], err = s.rowsAsMaps(r.Context(), `SELECT u.id, u.name, u.email,
			(SELECT count(*)::int FROM lesson_progress p WHERE p.user_id=u.id) AS lessons,
			(SELECT count(DISTINCT challenge_id)::int FROM submissions x WHERE x.user_id=u.id AND x.verdict='accepted') AS solved
			FROM class_members m JOIN users u ON u.id=m.user_id WHERE m.class_id=$1 ORDER BY u.name`, c.id)
		if err != nil {
			return nil, err
		}
		// Instructors see attempts on assigned challenges only, from the assignment onward.
		out["submissions"], err = s.rowsAsMaps(r.Context(), `SELECT DISTINCT x.id, x.user_id AS "userId", u.name, ch.title AS challenge, x.language, x.verdict,
			x.created_at AS "createdAt", (x.created_at > a.due_at) AS late `+reviewable+` WHERE a.class_id=$1 ORDER BY x.id DESC LIMIT 200`, c.id)
		return out, err
	})
	auth("POST /api/v1/classes/{id}/assignments", func(r *http.Request, u user) (any, error) {
		c, err := s.managedClass(r, u)
		if err != nil {
			return nil, err
		}
		var in struct {
			Title      string    `json:"title"`
			DueAt      time.Time `json:"dueAt"`
			Challenges []string  `json:"challenges"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		title, err := cleanName(in.Title)
		if err != nil {
			return nil, err
		}
		if len(in.Challenges) < 1 || len(in.Challenges) > 20 || !in.DueAt.After(time.Now()) {
			return nil, bad("Choose 1 to 20 challenges and a due date in the future.")
		}
		return map[string]bool{"ok": true}, s.InTx(r.Context(), func(tx *sql.Tx) error {
			var id int64
			if err := tx.QueryRowContext(r.Context(), "INSERT INTO assignments (class_id,title,due_at) VALUES ($1,$2,$3) RETURNING id", c.id, title, in.DueAt).Scan(&id); err != nil {
				return err
			}
			for _, slug := range in.Challenges {
				res, err := tx.ExecContext(r.Context(), `INSERT INTO assignment_challenges SELECT $1, id FROM challenges WHERE slug=$2 AND release_at<=now() ON CONFLICT DO NOTHING`, id, slug)
				if err != nil {
					return err
				}
				if n, _ := res.RowsAffected(); n != 1 {
					return bad("Unknown or repeated challenge: " + slug)
				}
			}
			_, err := tx.ExecContext(r.Context(), `INSERT INTO notifications (user_id,message,link)
				SELECT user_id, $2, $3 FROM class_members WHERE class_id=$1`, c.id, "New assignment: "+title, "/classes/"+r.PathValue("id"))
			return err
		})
	})
	auth("POST /api/v1/classes/{id}/remove", func(r *http.Request, u user) (any, error) {
		c, err := s.classAccess(r, u, atoi(r.PathValue("id")))
		if err != nil {
			return nil, err
		}
		var in struct {
			UserID int64 `json:"userId"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		if !c.manage && in.UserID != u.ID { // students may only leave
			return nil, errForbidden
		}
		_, err = s.DB.ExecContext(r.Context(), "DELETE FROM class_members WHERE class_id=$1 AND user_id=$2", c.id, in.UserID)
		return map[string]bool{"ok": true}, err
	})

	// A submission is visible to its author, or to a manager of a class that assigned it.
	reviewAccess := func(r *http.Request, u user) (author int64, manager bool, err error) {
		id := atoi(r.PathValue("id"))
		if err = s.DB.QueryRowContext(r.Context(), "SELECT user_id FROM submissions WHERE id=$1", id).Scan(&author); err != nil {
			return
		}
		err = s.DB.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 `+reviewable+` JOIN classes c ON c.id=a.class_id
			JOIN organization_members o ON o.organization_id=c.organization_id AND o.user_id=$2
			WHERE x.id=$1 AND (o.role='admin' OR (o.role='instructor' AND c.instructor_id=$2)))`, id, u.ID).Scan(&manager)
		if err == nil && !manager && author != u.ID {
			err = sql.ErrNoRows
		}
		return
	}
	auth("GET /api/v1/submissions/{id}", func(r *http.Request, u user) (any, error) {
		_, manager, err := reviewAccess(r, u)
		if err != nil {
			return nil, err
		}
		id := atoi(r.PathValue("id"))
		sub, err := s.rowsAsMaps(r.Context(), `SELECT ch.title AS challenge, x.language, x.verdict, x.passed, x.total, j.files::text AS files
			FROM submissions x JOIN challenges ch ON ch.id=x.challenge_id JOIN execution_jobs j ON j.id=x.job_id WHERE x.id=$1`, id)
		if err != nil || len(sub) != 1 {
			return nil, errors.Join(err, sql.ErrNoRows)
		}
		feedback, err := s.rowsAsMaps(r.Context(), `SELECT f.comment, coalesce(a.name,'Former instructor') AS author, f.created_at AS "createdAt"
			FROM submission_feedback f LEFT JOIN users a ON a.id=f.author_id WHERE f.submission_id=$1 ORDER BY f.id`, id)
		return map[string]any{"submission": sub[0], "feedback": feedback, "canComment": manager}, err
	})
	auth("POST /api/v1/submissions/{id}/feedback", func(r *http.Request, u user) (any, error) {
		author, manager, err := reviewAccess(r, u)
		if err != nil {
			return nil, err
		}
		if !manager {
			return nil, errForbidden
		}
		var in struct {
			Comment string `json:"comment"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		in.Comment = strings.TrimSpace(in.Comment)
		if in.Comment == "" || len(in.Comment) > 2000 {
			return nil, bad("Write a comment of up to 2000 characters.")
		}
		id := atoi(r.PathValue("id"))
		return map[string]bool{"ok": true}, s.InTx(r.Context(), func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(r.Context(), "INSERT INTO submission_feedback (submission_id,author_id,comment) VALUES ($1,$2,$3)", id, u.ID, in.Comment); err != nil {
				return err
			}
			return app.Notify(r.Context(), tx, author, "New feedback on your code", "/submissions/"+r.PathValue("id"))
		})
	})
}

// reviewable joins submissions to the assignments that entitle staff to see them.
const reviewable = `FROM submissions x JOIN users u ON u.id=x.user_id
	JOIN class_members m ON m.user_id=x.user_id
	JOIN assignments a ON a.class_id=m.class_id AND x.created_at >= a.created_at
	JOIN assignment_challenges ac ON ac.assignment_id=a.id AND ac.challenge_id=x.challenge_id
	JOIN challenges ch ON ch.id=x.challenge_id`

func (s *server) recordRoutes(h func(string, handler), auth authed) {
	auth("GET /api/v1/notifications", func(r *http.Request, u user) (any, error) {
		return s.rowsAsMaps(r.Context(), `SELECT id, message, link, read_at IS NOT NULL AS read, created_at AS "createdAt"
			FROM notifications WHERE user_id=$1 ORDER BY id DESC LIMIT 50`, u.ID)
	})
	auth("POST /api/v1/notifications/read", func(r *http.Request, u user) (any, error) {
		_, err := s.DB.ExecContext(r.Context(), "UPDATE notifications SET read_at=now() WHERE user_id=$1 AND read_at IS NULL", u.ID)
		return map[string]bool{"ok": true}, err
	})
	auth("GET /api/v1/certificates", func(r *http.Request, u user) (any, error) {
		return s.rowsAsMaps(r.Context(), `SELECT z.number, c.title, z.issued_at AS "issuedAt" FROM certificates z
			JOIN courses c ON c.id=z.course_id WHERE z.user_id=$1 ORDER BY z.id`, u.ID)
	})
	// Public: anyone holding the number can verify it. No email or ID is shown.
	h("GET /api/v1/certificates/{number}", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		list, err := s.rowsAsMaps(r.Context(), `SELECT z.number, z.recipient_name AS name, c.title, z.issued_at AS "issuedAt"
			FROM certificates z JOIN courses c ON c.id=z.course_id WHERE z.number=$1`, r.PathValue("number"))
		if err != nil || len(list) != 1 {
			return nil, errors.Join(err, sql.ErrNoRows)
		}
		return list[0], nil
	})
}
