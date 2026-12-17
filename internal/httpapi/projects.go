package httpapi

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"goforge/internal/language"
)

const maxProjects, keptVersions = 30, 20

type projectInput struct {
	Name     string          `json:"name"`
	Language string          `json:"language"`
	Files    []language.File `json:"files"`
}

func (p *projectInput) validate() ([]byte, error) {
	p.Name = strings.TrimSpace(p.Name)
	if len(p.Name) < 1 || len(p.Name) > 60 {
		return nil, bad("Give the project a name of up to 60 characters.")
	}
	a, ok := language.Get(p.Language)
	if !ok {
		return nil, bad("Unknown language.")
	}
	if err := language.Validate(a, p.Files); err != nil {
		return nil, bad(err.Error())
	}
	return json.Marshal(p.Files)
}

// Every query filters on user_id: another user's project does not exist.
func (s *server) projectRoutes(mux *http.ServeMux, auth authed) {
	auth("GET /api/v1/projects", func(r *http.Request, u user) (any, error) {
		return s.rowsAsMaps(r.Context(), `SELECT id,name,language,updated_at AS "updatedAt" FROM projects WHERE user_id=$1 ORDER BY updated_at DESC`, u.ID)
	})
	create := func(r *http.Request, u user, in projectInput) (any, error) {
		files, err := in.validate()
		if err != nil {
			return nil, err
		}
		var id int64
		err = s.InTx(r.Context(), func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(r.Context(), "SELECT 1 FROM users WHERE id=$1 FOR UPDATE", u.ID); err != nil {
				return err
			}
			var n int
			if err := tx.QueryRowContext(r.Context(), "SELECT count(*) FROM projects WHERE user_id=$1", u.ID).Scan(&n); err != nil {
				return err
			}
			if n >= maxProjects {
				return bad("You have reached the limit of 30 projects.")
			}
			return tx.QueryRowContext(r.Context(), "INSERT INTO projects (user_id,name,language,files) VALUES ($1,$2,$3,$4) RETURNING id",
				u.ID, in.Name, in.Language, files).Scan(&id)
		})
		return map[string]int64{"id": id}, err
	}
	load := func(r *http.Request, u user) (p projectInput, err error) {
		var files []byte
		err = s.DB.QueryRowContext(r.Context(), "SELECT name,language,files FROM projects WHERE id=$1 AND user_id=$2",
			atoi(r.PathValue("id")), u.ID).Scan(&p.Name, &p.Language, &files)
		if err == nil {
			err = json.Unmarshal(files, &p.Files)
		}
		return p, err
	}
	auth("POST /api/v1/projects", func(r *http.Request, u user) (any, error) {
		var in projectInput
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return create(r, u, in)
	})
	auth("GET /api/v1/projects/{id}", func(r *http.Request, u user) (any, error) { return load(r, u) })
	auth("POST /api/v1/projects/{id}", func(r *http.Request, u user) (any, error) {
		var in projectInput
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		old, err := load(r, u)
		if err != nil {
			return nil, err
		}
		in.Language = old.Language
		files, err := in.validate()
		if err != nil {
			return nil, err
		}
		id := atoi(r.PathValue("id"))
		return map[string]bool{"ok": true}, s.InTx(r.Context(), func(tx *sql.Tx) error {
			// Keep the previous content, at most one snapshot every five minutes.
			if _, err := tx.ExecContext(r.Context(), `INSERT INTO project_versions (project_id,files)
				SELECT id,files FROM projects WHERE id=$1 AND user_id=$2 AND files<>$3::jsonb AND NOT EXISTS
				(SELECT 1 FROM project_versions WHERE project_id=$1 AND created_at > now()-interval '5 minutes')`, id, u.ID, files); err != nil {
				return err
			}
			if _, err := tx.ExecContext(r.Context(), `DELETE FROM project_versions WHERE project_id=$1 AND id NOT IN
				(SELECT id FROM project_versions WHERE project_id=$1 ORDER BY id DESC LIMIT $2)`, id, keptVersions); err != nil {
				return err
			}
			_, err := tx.ExecContext(r.Context(), "UPDATE projects SET name=$3, files=$4, updated_at=now() WHERE id=$1 AND user_id=$2", id, u.ID, in.Name, files)
			return err
		})
	})
	auth("POST /api/v1/projects/{id}/delete", func(r *http.Request, u user) (any, error) {
		_, err := s.DB.ExecContext(r.Context(), "DELETE FROM projects WHERE id=$1 AND user_id=$2", atoi(r.PathValue("id")), u.ID)
		return map[string]bool{"ok": true}, err
	})
	auth("POST /api/v1/projects/{id}/duplicate", func(r *http.Request, u user) (any, error) {
		p, err := load(r, u)
		if err != nil {
			return nil, err
		}
		p.Name = p.Name[:min(len(p.Name), 53)] + " (copy)"
		p.Name = strings.ToValidUTF8(p.Name, "")
		return create(r, u, p)
	})
	auth("GET /api/v1/projects/{id}/versions", func(r *http.Request, u user) (any, error) {
		return s.rowsAsMaps(r.Context(), `SELECT v.id, v.created_at AS "createdAt" FROM project_versions v JOIN projects p ON p.id=v.project_id
			WHERE p.id=$1 AND p.user_id=$2 ORDER BY v.id DESC`, atoi(r.PathValue("id")), u.ID)
	})
	auth("GET /api/v1/projects/{id}/versions/{version}", func(r *http.Request, u user) (any, error) {
		var files []byte
		err := s.DB.QueryRowContext(r.Context(), `SELECT v.files FROM project_versions v JOIN projects p ON p.id=v.project_id
			WHERE p.id=$1 AND p.user_id=$2 AND v.id=$3`, atoi(r.PathValue("id")), u.ID, atoi(r.PathValue("version"))).Scan(&files)
		return map[string]any{"files": json.RawMessage(orNull(files))}, err
	})
	// A download is not JSON, so it bypasses the JSON handler wrapper.
	mux.HandleFunc("GET /api/v1/projects/{id}/export", func(w http.ResponseWriter, r *http.Request) {
		u, err := s.current(r)
		if err != nil {
			http.Error(w, "Please sign in.", 401)
			return
		}
		p, err := load(r, u)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		for _, f := range p.Files { // names were validated when saved
			out, err := z.Create(f.Name)
			if err == nil {
				_, err = out.Write([]byte(f.Content))
			}
			if err != nil {
				http.Error(w, "Export failed.", 500)
				return
			}
		}
		if err := z.Close(); err != nil {
			http.Error(w, "Export failed.", 500)
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="project.zip"`)
		w.Write(buf.Bytes())
	})
}
