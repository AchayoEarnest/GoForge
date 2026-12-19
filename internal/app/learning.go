package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"

	"goforge/database"
)

const LessonXP = 5

type SeedQuestion struct {
	Prompt      string   `json:"prompt"`
	Options     []string `json:"options"`
	Answer      int      `json:"answer"`
	Explanation string   `json:"explanation"`
}

type SeedLesson struct {
	Slug      string         `json:"slug"`
	Module    string         `json:"module"`
	Title     string         `json:"title"`
	Text      string         `json:"text"`
	Example   string         `json:"example"`
	Output    string         `json:"output"`
	Challenge string         `json:"challenge"`
	More      []string       `json:"more"`
	Quiz      []SeedQuestion `json:"quiz"`
}

type SeedCourse struct {
	Slug     string       `json:"slug"`
	Language string       `json:"language"`
	Level    string       `json:"level"`
	Title    string       `json:"title"`
	Summary  string       `json:"summary"`
	Lessons  []SeedLesson `json:"lessons"`
}

func SeedCourses() ([]SeedCourse, error) {
	b, err := database.FS.ReadFile("seeds/courses.json")
	if err != nil {
		return nil, err
	}
	var c []SeedCourse
	return c, json.Unmarshal(b, &c)
}

func seedCourses(ctx context.Context, tx *sql.Tx) error {
	courses, err := SeedCourses()
	if err != nil {
		return err
	}
	for ci, c := range courses {
		var courseID int64
		err := tx.QueryRowContext(ctx, `INSERT INTO courses (slug,language,title,summary,position,level) VALUES ($1,$2,$3,$4,$5,$6)
			ON CONFLICT (slug) DO UPDATE SET language=EXCLUDED.language, title=EXCLUDED.title, summary=EXCLUDED.summary,
			position=EXCLUDED.position, level=EXCLUDED.level RETURNING id`, c.Slug, c.Language, c.Title, c.Summary, ci, c.Level).Scan(&courseID)
		if err != nil {
			return err
		}
		for li, l := range c.Lessons {
			body, err := json.Marshal(map[string]any{"text": l.Text, "example": l.Example, "output": l.Output, "challenge": l.Challenge, "more": append([]string{}, l.More...)})
			if err != nil {
				return err
			}
			var id int64
			err = tx.QueryRowContext(ctx, `INSERT INTO lessons (course_id,slug,module,title,body,position) VALUES ($1,$2,$3,$4,$5,$6)
				ON CONFLICT (course_id,slug) DO UPDATE SET module=EXCLUDED.module, title=EXCLUDED.title, body=EXCLUDED.body,
				position=EXCLUDED.position RETURNING id`, courseID, l.Slug, l.Module, l.Title, body, li).Scan(&id)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "DELETE FROM quiz_questions WHERE lesson_id=$1", id); err != nil {
				return err
			}
			for qi, q := range l.Quiz {
				options, err := json.Marshal(q.Options)
				if err != nil {
					return err
				}
				if _, err := tx.ExecContext(ctx, "INSERT INTO quiz_questions VALUES ($1,$2,$3,$4,$5,$6)",
					id, qi, q.Prompt, options, q.Answer, q.Explanation); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type QuestionResult struct {
	Correct bool `json:"correct"`
	// Sent only for correct answers, so a wrong one is not simply given away.
	Explanation string `json:"explanation,omitempty"`
}

type QuizResult struct {
	Passed    bool             `json:"passed"`
	Results   []QuestionResult `json:"results"`
	XPAwarded int              `json:"xpAwarded"`
}

var ErrAnswerCount = errors.New("answer every question")

// GradeQuiz marks answers on the server. A lesson is complete when all are right.
func (a *App) GradeQuiz(ctx context.Context, user, lesson int64, answers []int) (QuizResult, error) {
	var out QuizResult
	err := a.InTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT 1 FROM users WHERE id=$1 FOR UPDATE", user); err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, "SELECT answer, explanation FROM quiz_questions WHERE lesson_id=$1 ORDER BY position", lesson)
		if err != nil {
			return err
		}
		defer rows.Close()
		score := 0
		for i := 0; rows.Next(); i++ {
			var answer int
			var why string
			if err := rows.Scan(&answer, &why); err != nil {
				return err
			}
			r := QuestionResult{Correct: i < len(answers) && answers[i] == answer}
			if r.Correct {
				r.Explanation, score = why, score+1
			}
			out.Results = append(out.Results, r)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(out.Results) == 0 || len(answers) != len(out.Results) {
			return ErrAnswerCount
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO quiz_attempts (user_id,lesson_id,score,total) VALUES ($1,$2,$3,$4)",
			user, lesson, score, len(out.Results)); err != nil {
			return err
		}
		out.Passed = score == len(out.Results)
		if !out.Passed {
			return nil
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO lesson_progress (user_id,lesson_id) VALUES ($1,$2) ON CONFLICT DO NOTHING", user, lesson); err != nil {
			return err
		}
		r, err := tx.ExecContext(ctx, `INSERT INTO xp_transactions (user_id,amount,source_type,source_id,language)
			SELECT $1, $2, 'lesson', $3, c.language FROM lessons l JOIN courses c ON c.id=l.course_id WHERE l.id=$4
			ON CONFLICT DO NOTHING`, user, LessonXP, strconv.FormatInt(lesson, 10), lesson)
		if err != nil {
			return err
		}
		if n, _ := r.RowsAffected(); n == 1 {
			out.XPAwarded = LessonXP
		}
		var finished bool
		err = tx.QueryRowContext(ctx, `SELECT NOT EXISTS(SELECT 1 FROM lessons l WHERE l.course_id=(SELECT course_id FROM lessons WHERE id=$2)
			AND NOT EXISTS(SELECT 1 FROM lesson_progress p WHERE p.lesson_id=l.id AND p.user_id=$1))`, user, lesson).Scan(&finished)
		if err != nil || !finished {
			return err
		}
		if err := certify(ctx, tx, user, lesson); err != nil {
			return err
		}
		return unlock(ctx, tx, user, "course_complete")
	})
	return out, err
}
