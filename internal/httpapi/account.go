package httpapi

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// deliver emails a link, or in development shows it instead.
func (s *server) deliver(to, subject, link string, out map[string]string) {
	if s.cfg.Mail.Enabled() {
		// Sent in the background so response time does not reveal whether the account exists.
		go func() {
			if err := s.cfg.Mail.Send(to, subject, subject+":\n\n"+link+"\n\nIf you did not ask for this, ignore this message."); err != nil {
				slog.Error("email failed", "err", err)
			}
		}()
	}
	if s.cfg.ShowDevLinks {
		slog.Info("email link (development only)", "link", link)
		out["devLink"] = link
	}
}

func (s *server) accountRoutes(h func(string, handler), auth authed) {
	h("POST /api/v1/auth/forgot-password", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		var in credentials
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		email := strings.ToLower(strings.TrimSpace(in.Email))
		if err := s.limit(r.Context(), "forgot:"+digest(email), 3, time.Hour); err != nil {
			return nil, err
		}
		out := map[string]string{"message": "If that account exists, a reset link has been sent."}
		t := token()
		res, err := s.DB.ExecContext(r.Context(), `INSERT INTO email_tokens (token_hash,user_id,expires_at,purpose)
			SELECT $1, id, $2, 'reset' FROM users WHERE email=$3`, digest(t), time.Now().Add(time.Hour), email)
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n == 1 {
			s.deliver(email, "Reset your GoForge password", s.cfg.Origin+"/reset?token="+t, out)
		}
		return out, nil
	})
	h("POST /api/v1/auth/reset-password", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Token    string `json:"token"`
			Password string `json:"password"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		hash, err := newPasswordHash(in.Password)
		if err != nil {
			return nil, err
		}
		err = s.InTx(r.Context(), func(tx *sql.Tx) error {
			var id int64
			err := tx.QueryRowContext(r.Context(), `DELETE FROM email_tokens WHERE token_hash=$1 AND purpose='reset' AND expires_at>now()
				RETURNING user_id`, digest(in.Token)).Scan(&id)
			if errors.Is(err, sql.ErrNoRows) {
				return bad("This link is invalid or has expired.")
			} else if err != nil {
				return err
			}
			// Following the link proves control of the address.
			return setPassword(r, tx, id, hash)
		})
		return map[string]bool{"ok": true}, err
	})

	// checkPassword re-authenticates before a sensitive change.
	checkPassword := func(r *http.Request, u user, password string) error {
		if err := s.limit(r.Context(), "reauth:"+u.Email, 10, time.Minute); err != nil {
			return err
		}
		var hash string
		if err := s.DB.QueryRowContext(r.Context(), "SELECT password_hash FROM users WHERE id=$1", u.ID).Scan(&hash); err != nil {
			return err
		}
		if !CheckPassword(hash, password) {
			return apiError{403, "bad_password", "Your current password is wrong."}
		}
		return nil
	}
	type passwords struct {
		Current  string `json:"current"`
		Password string `json:"password"`
	}
	auth("POST /api/v1/account/password", func(r *http.Request, u user) (any, error) {
		var in passwords
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		if err := checkPassword(r, u, in.Current); err != nil {
			return nil, err
		}
		hash, err := newPasswordHash(in.Password)
		if err != nil {
			return nil, err
		}
		// All sessions end, including this one.
		return map[string]bool{"ok": true}, s.InTx(r.Context(), func(tx *sql.Tx) error { return setPassword(r, tx, u.ID, hash) })
	})
	auth("POST /api/v1/account/delete", func(r *http.Request, u user) (any, error) {
		var in passwords
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		if err := checkPassword(r, u, in.Current); err != nil {
			return nil, err
		}
		if err := s.beforeDelete(r, u.ID); err != nil {
			return nil, err
		}
		_, err := s.DB.ExecContext(r.Context(), "DELETE FROM users WHERE id=$1", u.ID)
		return map[string]bool{"ok": true}, err
	})
	auth("GET /api/v1/account/export", func(r *http.Request, u user) (any, error) {
		out := map[string]any{"profile": u}
		for name, q := range exportQueries {
			rows, err := s.rowsAsMaps(r.Context(), q, u.ID)
			if err != nil {
				return nil, err
			}
			out[name] = rows
		}
		return out, nil
	})
}

var exportQueries = map[string]string{
	"executions":   "SELECT kind,language,status,files::text,stdin,created_at FROM execution_jobs WHERE user_id=$1 ORDER BY id",
	"submissions":  "SELECT challenge_id,language,verdict,passed,total,created_at FROM submissions WHERE user_id=$1 ORDER BY id",
	"xp":           "SELECT amount,source_type,source_id,created_at FROM xp_transactions WHERE user_id=$1 ORDER BY id",
	"lessons":      "SELECT lesson_id,completed_at FROM lesson_progress WHERE user_id=$1",
	"quizAttempts": "SELECT lesson_id,score,total,created_at FROM quiz_attempts WHERE user_id=$1 ORDER BY id",
	"projects":     "SELECT name,language,files::text,created_at,updated_at FROM projects WHERE user_id=$1 ORDER BY id",
	"achievements": "SELECT achievement,earned_at FROM user_achievements WHERE user_id=$1",
	"comments":     "SELECT body,created_at FROM comments WHERE user_id=$1",
	"certificates": "SELECT number,issued_at FROM certificates WHERE user_id=$1",
	"classes":      "SELECT c.name,m.joined_at FROM class_members m JOIN classes c ON c.id=m.class_id WHERE m.user_id=$1",
	"feedback":     "SELECT f.comment,f.created_at FROM submission_feedback f JOIN submissions s ON s.id=f.submission_id WHERE s.user_id=$1",
}

func newPasswordHash(p string) (string, error) {
	if len(p) < 10 || len(p) > 200 {
		return "", bad("Use a password of at least 10 characters.")
	}
	return HashPassword(p)
}

func setPassword(r *http.Request, tx *sql.Tx, id int64, hash string) error {
	for _, q := range []string{"DELETE FROM sessions WHERE user_id=$1", "DELETE FROM email_tokens WHERE user_id=$1"} {
		if _, err := tx.ExecContext(r.Context(), q, id); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(r.Context(), "UPDATE users SET password_hash=$2, verified_at=coalesce(verified_at,now()) WHERE id=$1", id, hash)
	return err
}

// beforeDelete stops an institution being left with no administrator.
func (s *server) beforeDelete(r *http.Request, id int64) error {
	var stranded bool
	err := s.DB.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM organization_members m WHERE m.user_id=$1 AND m.role='admin'
		AND NOT EXISTS(SELECT 1 FROM organization_members o WHERE o.organization_id=m.organization_id AND o.role='admin' AND o.user_id<>$1)
		AND EXISTS(SELECT 1 FROM organization_members o WHERE o.organization_id=m.organization_id AND o.user_id<>$1))`, id).Scan(&stranded)
	if err == nil && stranded {
		return bad("You are the only administrator of an institution with other members.")
	}
	return err
}
