package app

import (
	"context"
	"database/sql"
	"strconv"
	"time"
)

type Achievement struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

var Achievements = []Achievement{
	{"first_program", "First Program", "Run a program successfully."},
	{"first_solve", "Problem Solver", "Pass every test of a challenge."},
	{"bug_hunter", "Bug Hunter", "Solve a challenge after a failed attempt."},
	{"five_solved", "Function Pro", "Solve five different challenges."},
	{"polyglot", "Polyglot Programmer", "Solve challenges in three languages."},
	{"streak_7", "Seven-Day Streak", "Learn or solve something seven days in a row."},
	{"course_complete", "Course Finisher", "Complete every lesson of a course."},
}

var levels = []struct {
	XP   int
	Name string
}{{0, "Coding Newbie"}, {30, "Code Explorer"}, {80, "Syntax Apprentice"}, {160, "Logic Builder"}, {300, "Junior Developer"},
	{500, "Software Builder"}, {800, "Algorithm Specialist"}, {1200, "Software Engineer"}, {1800, "Senior Coder"}, {2600, "Coding Legend"}}

// Level returns the level number, its name and the XP needed for the next one.
func Level(xp int) (n int, name string, next int) {
	for i, l := range levels {
		if xp >= l.XP {
			n, name = i+1, l.Name
		} else {
			return n, name, l.XP
		}
	}
	return n, name, 0
}

// Streaks takes distinct active days, newest first. An active day is a UTC day
// with an accepted submission or a completed lesson.
func Streaks(days []time.Time, now time.Time) (current, longest int) {
	today := now.UTC().Truncate(24 * time.Hour)
	run := 0
	for i, d := range days {
		if i > 0 && days[i-1].Sub(d) == 24*time.Hour {
			run++
		} else {
			run = 1
		}
		longest = max(longest, run)
		// The run containing the newest day is current if it is today or yesterday.
		if run == i+1 && today.Sub(days[0]) <= 24*time.Hour {
			current = run
		}
	}
	return current, longest
}

type querier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func ActiveDays(ctx context.Context, q querier, user int64) ([]time.Time, error) {
	rows, err := q.QueryContext(ctx, `SELECT to_char(at AT TIME ZONE 'UTC','YYYY-MM-DD') d FROM (
			SELECT created_at AS at FROM submissions WHERE user_id=$1 AND verdict='accepted'
			UNION ALL SELECT completed_at FROM lesson_progress WHERE user_id=$1) x
		GROUP BY 1 ORDER BY 1 DESC`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var days []time.Time
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		d, err := time.Parse("2006-01-02", s)
		if err != nil {
			return nil, err
		}
		days = append(days, d)
	}
	return days, rows.Err()
}

func unlock(ctx context.Context, tx *sql.Tx, user int64, id string) error {
	r, err := tx.ExecContext(ctx, "INSERT INTO user_achievements (user_id,achievement) VALUES ($1,$2) ON CONFLICT DO NOTHING", user, id)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 1 {
		for _, a := range Achievements {
			if a.ID == id {
				return Notify(ctx, tx, user, "Achievement unlocked: "+a.Name, "/dashboard")
			}
		}
	}
	return nil
}

// reward runs in the same transaction that records the submission.
func reward(ctx context.Context, tx *sql.Tx, user, challenge int64, language string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO xp_transactions (user_id,amount,source_type,source_id,language)
		SELECT $1, xp, 'challenge', $2, $3 FROM challenges WHERE id=$4 ON CONFLICT DO NOTHING`,
		user, strconv.FormatInt(challenge, 10), language, challenge)
	if err != nil {
		return err
	}
	var solved, langs, failures int
	err = tx.QueryRowContext(ctx, `SELECT count(DISTINCT challenge_id) FILTER (WHERE verdict='accepted'),
		count(DISTINCT language) FILTER (WHERE verdict='accepted'),
		count(*) FILTER (WHERE verdict<>'accepted' AND challenge_id=$2) FROM submissions WHERE user_id=$1`, user, challenge).
		Scan(&solved, &langs, &failures)
	if err != nil {
		return err
	}
	days, err := ActiveDays(ctx, tx, user)
	if err != nil {
		return err
	}
	current, _ := Streaks(days, time.Now())
	for id, ok := range map[string]bool{"first_solve": solved >= 1, "five_solved": solved >= 5, "polyglot": langs >= 3,
		"bug_hunter": failures > 0, "streak_7": current >= 7} {
		if ok {
			if err := unlock(ctx, tx, user, id); err != nil {
				return err
			}
		}
	}
	return nil
}
