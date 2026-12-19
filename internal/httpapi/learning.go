package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"goforge/internal/app"
)

func (s *server) learningRoutes(auth authed) {
	auth("GET /api/v1/courses", func(r *http.Request, u user) (any, error) {
		return s.rowsAsMaps(r.Context(), `SELECT c.slug, c.language, c.level, c.title, c.summary, count(l.id)::int AS lessons,
			count(p.lesson_id)::int AS completed FROM courses c JOIN lessons l ON l.course_id=c.id
			LEFT JOIN lesson_progress p ON p.lesson_id=l.id AND p.user_id=$1 GROUP BY c.id ORDER BY c.position`, u.ID)
	})
	auth("GET /api/v1/courses/{course}", func(r *http.Request, u user) (any, error) {
		var title, summary, lang, level string
		err := s.DB.QueryRowContext(r.Context(), "SELECT title,summary,language,level FROM courses WHERE slug=$1", r.PathValue("course")).
			Scan(&title, &summary, &lang, &level)
		if err != nil {
			return nil, err
		}
		lessons, err := s.rowsAsMaps(r.Context(), `SELECT l.slug, l.module, l.title,
			EXISTS(SELECT 1 FROM lesson_progress p WHERE p.lesson_id=l.id AND p.user_id=$1) AS completed
			FROM lessons l JOIN courses c ON c.id=l.course_id WHERE c.slug=$2 ORDER BY l.position`, u.ID, r.PathValue("course"))
		return map[string]any{"title": title, "summary": summary, "language": lang, "level": level, "lessons": lessons}, err
	})
	lessonID := func(r *http.Request) (id int64, err error) {
		err = s.DB.QueryRowContext(r.Context(), `SELECT l.id FROM lessons l JOIN courses c ON c.id=l.course_id
			WHERE c.slug=$1 AND l.slug=$2`, r.PathValue("course"), r.PathValue("lesson")).Scan(&id)
		return id, err
	}
	auth("GET /api/v1/courses/{course}/lessons/{lesson}", func(r *http.Request, u user) (any, error) {
		id, err := lessonID(r)
		if err != nil {
			return nil, err
		}
		var title, lang string
		var body []byte
		var completed bool
		err = s.DB.QueryRowContext(r.Context(), `SELECT l.title, c.language, l.body,
			EXISTS(SELECT 1 FROM lesson_progress p WHERE p.lesson_id=l.id AND p.user_id=$1)
			FROM lessons l JOIN courses c ON c.id=l.course_id WHERE l.id=$2`, u.ID, id).Scan(&title, &lang, &body, &completed)
		if err != nil {
			return nil, err
		}
		// Answers and explanations are deliberately not selected.
		rows, err := s.DB.QueryContext(r.Context(), "SELECT prompt, options FROM quiz_questions WHERE lesson_id=$1 ORDER BY position", id)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		quiz := []map[string]any{}
		for rows.Next() {
			var prompt string
			var options []byte
			if err := rows.Scan(&prompt, &options); err != nil {
				return nil, err
			}
			quiz = append(quiz, map[string]any{"prompt": prompt, "options": json.RawMessage(options)})
		}
		return map[string]any{"title": title, "language": lang, "body": json.RawMessage(body), "completed": completed, "quiz": quiz}, rows.Err()
	})
	auth("POST /api/v1/courses/{course}/lessons/{lesson}/quiz", func(r *http.Request, u user) (any, error) {
		var in struct {
			Answers []int `json:"answers"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		id, err := lessonID(r)
		if err != nil {
			return nil, err
		}
		if err := s.limit(r.Context(), "quiz:"+strconv.FormatInt(u.ID, 10), 10, time.Minute); err != nil {
			return nil, err
		}
		out, err := s.GradeQuiz(r.Context(), u.ID, id, in.Answers)
		if errors.Is(err, app.ErrAnswerCount) {
			return nil, bad("Answer every question.")
		}
		return out, err
	})

	auth("GET /api/v1/student/preferences", func(r *http.Request, u user) (any, error) {
		var show bool
		err := s.DB.QueryRowContext(r.Context(), "SELECT show_on_leaderboard FROM users WHERE id=$1", u.ID).Scan(&show)
		return map[string]bool{"showOnLeaderboard": show}, err
	})
	auth("POST /api/v1/student/preferences", func(r *http.Request, u user) (any, error) {
		var in struct {
			Show *bool `json:"showOnLeaderboard"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		if in.Show == nil {
			return nil, bad("showOnLeaderboard is required.")
		}
		_, err := s.DB.ExecContext(r.Context(), "UPDATE users SET show_on_leaderboard=$2 WHERE id=$1", u.ID, *in.Show)
		return map[string]bool{"showOnLeaderboard": *in.Show}, err
	})
}
