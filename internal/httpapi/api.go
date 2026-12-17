// Package httpapi is the thin HTTP layer over package app.
package httpapi

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"goforge/internal/app"
	mailer "goforge/internal/mail"
)

type Config struct {
	Origin        string // the web app's origin, for CSRF protection and links
	SecureCookies bool
	ShowDevLinks  bool // local development only: return emailed links
	Mail          mailer.Sender
}

type server struct {
	*app.App
	cfg Config
}

type user struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type apiError struct {
	status        int
	code, message string
}

func (e apiError) Error() string { return e.message }

func bad(msg string) error { return apiError{400, "invalid_request", msg} }

var (
	errAuth     = apiError{401, "unauthenticated", "Please sign in."}
	errNotFound = apiError{404, "not_found", "Not found."}
	errRate     = apiError{429, "rate_limited", "Too many requests. Please wait a moment."}
)

type handler func(w http.ResponseWriter, r *http.Request) (any, error)

func New(a *app.App, cfg Config) http.Handler {
	s := &server{a, cfg}
	mux := http.NewServeMux()
	h := func(pattern string, f handler) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			v, err := f(w, r)
			status := 200
			if err != nil {
				var e apiError
				switch {
				case errors.As(err, &e):
				case errors.Is(err, sql.ErrNoRows):
					e = errNotFound
				case errors.Is(err, app.ErrBusy):
					e = apiError{429, "too_many_jobs", err.Error()}
				case errors.Is(err, app.ErrDisabled):
					e = apiError{409, "language_disabled", err.Error()}
				default:
					slog.Error("request", "path", r.URL.Path, "err", err)
					e = apiError{500, "internal", "Something went wrong."}
				}
				status, v = e.status, map[string]any{"error": map[string]string{"code": e.code, "message": e.message}}
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			json.NewEncoder(w).Encode(v)
		})
	}
	auth := func(pattern string, f func(*http.Request, user) (any, error)) {
		h(pattern, func(_ http.ResponseWriter, r *http.Request) (any, error) {
			u, err := s.current(r)
			if err != nil {
				return nil, err
			}
			return f(r, u)
		})
	}

	h("GET /healthz", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		if _, err := s.DB.ExecContext(r.Context(), "SELECT 1"); err != nil {
			return nil, err
		}
		v, err := s.Redis.Do(r.Context(), "KEYS", "gf:worker:*")
		workers, _ := v.([]any)
		return map[string]any{"status": "ok", "workers": len(workers)}, err
	})
	h("POST /api/v1/auth/register", s.register)
	h("POST /api/v1/auth/verify", s.verify)
	h("POST /api/v1/auth/login", s.login)
	h("POST /api/v1/auth/logout", s.logout)
	auth("GET /api/v1/auth/me", func(_ *http.Request, u user) (any, error) { return u, nil })
	s.routes(h, auth)
	s.accountRoutes(h, auth)
	s.institutionRoutes(auth)
	s.recordRoutes(h, auth)
	s.competitionRoutes(auth)
	s.communityRoutes(auth)
	s.adminRoutes(auth)
	s.projectRoutes(mux, auth)
	return s.protect(mux)
}

// protect rejects cross-site writes and oversized bodies.
func (s *server) protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			o := r.Header.Get("Origin")
			if (o != "" && o != s.cfg.Origin) || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				http.Error(w, `{"error":{"code":"forbidden","message":"Cross-site request rejected."}}`, 403)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 256<<10)
		}
		next.ServeHTTP(w, r)
	})
}

func decode(r *http.Request, v any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return bad("The request body is not valid.")
	}
	return nil
}

func (s *server) limit(ctx context.Context, key string, n int64, window time.Duration) error {
	ok, err := s.Redis.Allow(ctx, "gf:rate:"+key, n, window)
	if err == nil && !ok {
		return errRate
	}
	return err
}

const iterations = 600_000

func token() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func digest(t string) string {
	h := sha256.Sum256([]byte(t))
	return base64.RawStdEncoding.EncodeToString(h[:])
}

// HashPassword uses PBKDF2-HMAC-SHA256 with a random salt.
func HashPassword(p string) (string, error) {
	salt := make([]byte, 16)
	rand.Read(salt)
	k, err := pbkdf2.Key(sha256.New, p, salt, iterations, 32)
	if err != nil {
		return "", err
	}
	e := base64.RawStdEncoding.EncodeToString
	return "pbkdf2-sha256$" + strconv.Itoa(iterations) + "$" + e(salt) + "$" + e(k), nil
}

func CheckPassword(hash, p string) bool {
	parts := strings.Split(hash, "$")
	if len(parts) != 4 {
		return false
	}
	n, err := strconv.Atoi(parts[1])
	salt, err2 := base64.RawStdEncoding.DecodeString(parts[2])
	want, err3 := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil || err2 != nil || err3 != nil {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, p, salt, n, len(want))
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}

// Compared against when the email is unknown, so timing does not reveal it.
var dummyHash, _ = HashPassword("not-a-real-password")

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

func (s *server) register(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in credentials
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	in.Email, in.Name = strings.ToLower(strings.TrimSpace(in.Email)), strings.TrimSpace(in.Name)
	addr, err := mail.ParseAddress(in.Email)
	switch {
	case err != nil || addr.Address != in.Email || len(in.Email) > 200:
		return nil, bad("Enter a valid email address.")
	case len(in.Name) < 1 || len(in.Name) > 60:
		return nil, bad("Enter your name (up to 60 characters).")
	case len(in.Password) < 10 || len(in.Password) > 200:
		return nil, bad("Use a password of at least 10 characters.")
	}
	if err := s.limit(r.Context(), "register", 60, time.Hour); err != nil {
		return nil, err
	}
	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	t := token()
	created := false
	err = s.InTx(r.Context(), func(tx *sql.Tx) error {
		var id int64
		err := tx.QueryRowContext(r.Context(), "INSERT INTO users (email,name,password_hash) VALUES ($1,$2,$3) ON CONFLICT (email) DO NOTHING RETURNING id",
			in.Email, in.Name, hash).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil // same response, so accounts cannot be enumerated
		} else if err != nil {
			return err
		}
		created = true
		_, err = tx.ExecContext(r.Context(), "INSERT INTO email_tokens (token_hash,user_id,expires_at) VALUES ($1,$2,$3)", digest(t), id, time.Now().Add(24*time.Hour))
		return err
	})
	if err != nil {
		return nil, err
	}
	out := map[string]string{"message": "Check your email for a verification link."}
	if created {
		s.deliver(in.Email, "Verify your GoForge account", s.cfg.Origin+"/verify?token="+t, out)
	}
	return out, nil
}

func (s *server) verify(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		Token string `json:"token"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	res, err := s.DB.ExecContext(r.Context(), `WITH t AS (DELETE FROM email_tokens WHERE token_hash=$1 AND purpose='verify' AND expires_at>now() RETURNING user_id)
		UPDATE users SET verified_at=now() FROM t WHERE users.id=t.user_id`, digest(in.Token))
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, bad("This link is invalid or has expired.")
	}
	return map[string]bool{"verified": true}, nil
}

func (s *server) cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: "gf_session", Value: value, Path: "/", MaxAge: maxAge, HttpOnly: true, Secure: s.cfg.SecureCookies, SameSite: http.SameSiteLaxMode}
}

func (s *server) login(w http.ResponseWriter, r *http.Request) (any, error) {
	var in credentials
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if err := s.limit(r.Context(), "login:"+digest(in.Email), 10, time.Minute); err != nil {
		return nil, err
	}
	var u user
	var hash string
	var verified bool
	err := s.DB.QueryRowContext(r.Context(), "SELECT id,name,email,role,password_hash,verified_at IS NOT NULL FROM users WHERE email=$1", in.Email).
		Scan(&u.ID, &u.Name, &u.Email, &u.Role, &hash, &verified)
	if errors.Is(err, sql.ErrNoRows) {
		hash = dummyHash
	} else if err != nil {
		return nil, err
	}
	if !CheckPassword(hash, in.Password) || u.ID == 0 {
		return nil, apiError{401, "bad_credentials", "Wrong email or password."}
	}
	if !verified {
		return nil, apiError{403, "unverified", "Verify your email address first."}
	}
	t := token()
	if _, err := s.DB.ExecContext(r.Context(), "INSERT INTO sessions VALUES ($1,$2,$3)", digest(t), u.ID, time.Now().Add(14*24*time.Hour)); err != nil {
		return nil, err
	}
	if _, err := s.DB.ExecContext(r.Context(), "INSERT INTO audit_logs (user_id,action) VALUES ($1,'login')", u.ID); err != nil {
		return nil, err
	}
	http.SetCookie(w, s.cookie(t, 14*24*3600))
	return u, nil
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) (any, error) {
	if c, err := r.Cookie("gf_session"); err == nil {
		if _, err := s.DB.ExecContext(r.Context(), "DELETE FROM sessions WHERE token_hash=$1", digest(c.Value)); err != nil {
			return nil, err
		}
	}
	http.SetCookie(w, s.cookie("", -1))
	return map[string]bool{"ok": true}, nil
}

func (s *server) current(r *http.Request) (user, error) {
	var u user
	c, err := r.Cookie("gf_session")
	if err != nil {
		return u, errAuth
	}
	err = s.DB.QueryRowContext(r.Context(), `SELECT u.id,u.name,u.email,u.role FROM sessions s JOIN users u ON u.id=s.user_id
		WHERE s.token_hash=$1 AND s.expires_at>now()`, digest(c.Value)).Scan(&u.ID, &u.Name, &u.Email, &u.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return u, errAuth
	}
	return u, err
}
