package app

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base32"
)

// Code returns a random, unguessable, easy-to-type identifier.
func Code(bytes int) string {
	b := make([]byte, bytes)
	rand.Read(b)
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
}

func Notify(ctx context.Context, tx *sql.Tx, user int64, message, link string) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO notifications (user_id,message,link) VALUES ($1,$2,$3)", user, message, link)
	return err
}

// certify issues a course certificate once, keeping the name as it was then.
func certify(ctx context.Context, tx *sql.Tx, user, lesson int64) error {
	var number, title string
	err := tx.QueryRowContext(ctx, `WITH c AS (SELECT c.id, c.title FROM lessons l JOIN courses c ON c.id=l.course_id WHERE l.id=$3),
		ins AS (INSERT INTO certificates (number,user_id,course_id,recipient_name)
			SELECT $1, u.id, c.id, u.name FROM users u, c WHERE u.id=$2 ON CONFLICT DO NOTHING RETURNING number)
		SELECT ins.number, c.title FROM ins, c`, "GF-"+Code(10), user, lesson).Scan(&number, &title)
	if err == sql.ErrNoRows {
		return nil
	} else if err != nil {
		return err
	}
	return Notify(ctx, tx, user, "Certificate earned: "+title, "/certificates/"+number)
}
