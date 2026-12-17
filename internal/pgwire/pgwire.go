// Package pgwire is a small PostgreSQL driver for database/sql, built on the
// standard library only. It supports the extended query protocol with text
// encoding, trust/cleartext/SCRAM-SHA-256 authentication and transactions.
// It does NOT support TLS: use it only over a private network. To switch to
// pgx, change the driver import and name; no query needs to change.
package pgwire

import (
	"bufio"
	"context"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func init() { sql.Register("pgwire", drv{}) }

// Error is a server error. Code is the SQLSTATE (23505 = unique violation).
type Error struct{ Code, Message string }

func (e *Error) Error() string { return "postgres " + e.Code + ": " + e.Message }

type drv struct{}

type conn struct {
	c      net.Conn
	r      *bufio.Reader
	broken bool
}

func (drv) Open(dsn string) (driver.Conn, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return nil, errors.New("pgwire: invalid DATABASE_URL")
	}
	host := u.Host
	if u.Port() == "" {
		host = net.JoinHostPort(u.Hostname(), "5432")
	}
	nc, err := net.DialTimeout("tcp", host, 5*time.Second)
	if err != nil {
		return nil, err
	}
	c := &conn{c: nc, r: bufio.NewReader(nc)}
	nc.SetDeadline(time.Now().Add(10 * time.Second))
	pass, _ := u.User.Password()
	if err := c.startup(u.User.Username(), pass, strings.TrimPrefix(u.Path, "/")); err != nil {
		nc.Close()
		return nil, err
	}
	nc.SetDeadline(time.Time{})
	return c, nil
}

type msg struct{ b []byte }

func (m *msg) str(s string) { m.b = append(append(m.b, s...), 0) }
func (m *msg) i16(v int)    { m.b = binary.BigEndian.AppendUint16(m.b, uint16(v)) }
func (m *msg) i32(v int)    { m.b = binary.BigEndian.AppendUint32(m.b, uint32(v)) }

func frame(dst []byte, typ byte, body []byte) []byte {
	if typ != 0 {
		dst = append(dst, typ)
	}
	dst = binary.BigEndian.AppendUint32(dst, uint32(len(body)+4))
	return append(dst, body...)
}

func (c *conn) send(b []byte) error {
	_, err := c.c.Write(b)
	if err != nil {
		c.broken = true
	}
	return err
}

func (c *conn) recv() (byte, []byte, error) {
	var h [5]byte
	if _, err := io.ReadFull(c.r, h[:]); err != nil {
		c.broken = true
		return 0, nil, err
	}
	n := int(binary.BigEndian.Uint32(h[1:])) - 4
	if n < 0 || n > 64<<20 {
		c.broken = true
		return 0, nil, errors.New("pgwire: bad message length")
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(c.r, b); err != nil {
		c.broken = true
		return 0, nil, err
	}
	return h[0], b, nil
}

func parseError(b []byte) *Error {
	e := &Error{}
	for _, f := range strings.Split(string(b), "\x00") {
		if len(f) > 1 && f[0] == 'C' {
			e.Code = f[1:]
		}
		if len(f) > 1 && f[0] == 'M' {
			e.Message = f[1:]
		}
	}
	return e
}

func (c *conn) startup(user, pass, db string) error {
	var m msg
	m.i32(196608)
	m.str("user")
	m.str(user)
	m.str("database")
	m.str(db)
	m.str("TimeZone")
	m.str("UTC")
	m.b = append(m.b, 0)
	if err := c.send(frame(nil, 0, m.b)); err != nil {
		return err
	}
	var sc scram
	for {
		t, b, err := c.recv()
		if err != nil {
			return err
		}
		switch t {
		case 'E':
			return parseError(b)
		case 'Z':
			return nil
		case 'R':
			if len(b) < 4 {
				return errors.New("pgwire: short auth message")
			}
			switch binary.BigEndian.Uint32(b) {
			case 0:
			case 3:
				var p msg
				p.str(pass)
				err = c.send(frame(nil, 'p', p.b))
			case 10:
				first := sc.first()
				var p msg
				p.str("SCRAM-SHA-256")
				p.i32(len(first))
				p.b = append(p.b, first...)
				err = c.send(frame(nil, 'p', p.b))
			case 11:
				var final string
				if final, err = sc.final(pass, string(b[4:])); err == nil {
					err = c.send(frame(nil, 'p', []byte(final)))
				}
			case 12:
				if string(b[4:]) != "v="+sc.serverSig {
					return errors.New("pgwire: server signature mismatch")
				}
			default:
				return errors.New("pgwire: unsupported authentication method")
			}
			if err != nil {
				return err
			}
		}
	}
}

type scram struct{ nonce, bare, serverSig string }

func (s *scram) first() string {
	b := make([]byte, 18)
	rand.Read(b)
	s.nonce = base64.StdEncoding.EncodeToString(b)
	s.bare = "n=,r=" + s.nonce
	return "n,," + s.bare
}

func mac(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}

func (s *scram) final(pass, server string) (string, error) {
	attr := map[string]string{}
	for _, p := range strings.Split(server, ",") {
		if len(p) > 2 {
			attr[p[:1]] = p[2:]
		}
	}
	salt, err := base64.StdEncoding.DecodeString(attr["s"])
	iter, err2 := strconv.Atoi(attr["i"])
	if err != nil || err2 != nil || !strings.HasPrefix(attr["r"], s.nonce) {
		return "", errors.New("pgwire: invalid SCRAM challenge")
	}
	salted, err := pbkdf2.Key(sha256.New, pass, salt, iter, 32)
	if err != nil {
		return "", err
	}
	clientKey := mac(salted, "Client Key")
	stored := sha256.Sum256(clientKey)
	noProof := "c=biws,r=" + attr["r"]
	auth := s.bare + "," + server + "," + noProof
	sig := mac(stored[:], auth)
	for i := range sig {
		sig[i] ^= clientKey[i]
	}
	s.serverSig = base64.StdEncoding.EncodeToString(mac(mac(salted, "Server Key"), auth))
	return noProof + ",p=" + base64.StdEncoding.EncodeToString(sig), nil
}

type result struct {
	cols []string
	oids []uint32
	rows [][]driver.Value
	n    int64
}

func (c *conn) query(ctx context.Context, q string, args []driver.NamedValue) (*result, error) {
	if c.broken {
		return nil, driver.ErrBadConn
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(30 * time.Second)
	}
	c.c.SetDeadline(deadline)
	var p, b, d, e msg
	p.str("")
	p.str(q)
	p.i16(0)
	b.str("")
	b.str("")
	b.i16(0)
	b.i16(len(args))
	for _, a := range args {
		var s string
		switch v := a.Value.(type) {
		case nil:
			b.i32(-1)
			continue
		case time.Time:
			s = v.UTC().Format(time.RFC3339Nano)
		case []byte:
			s = string(v)
		default:
			s = fmt.Sprint(v)
		}
		b.i32(len(s))
		b.b = append(b.b, s...)
	}
	b.i16(0)
	d.b = []byte{'P', 0}
	e.str("")
	e.i32(0)
	out := frame(nil, 'P', p.b)
	out = frame(out, 'B', b.b)
	out = frame(out, 'D', d.b)
	out = frame(out, 'E', e.b)
	out = frame(out, 'S', nil)
	if err := c.send(out); err != nil {
		return nil, err
	}
	res := &result{}
	var failed error
	for {
		t, body, err := c.recv()
		if err != nil {
			return nil, err
		}
		switch t {
		case 'E':
			failed = parseError(body)
		case 'Z':
			return res, failed
		case 'T':
			n := int(binary.BigEndian.Uint16(body))
			body = body[2:]
			for i := 0; i < n; i++ {
				z := strings.IndexByte(string(body), 0)
				res.cols = append(res.cols, string(body[:z]))
				res.oids = append(res.oids, binary.BigEndian.Uint32(body[z+7:]))
				body = body[z+19:]
			}
		case 'D':
			n := int(binary.BigEndian.Uint16(body))
			body = body[2:]
			row := make([]driver.Value, n)
			for i := 0; i < n; i++ {
				l := int(int32(binary.BigEndian.Uint32(body)))
				body = body[4:]
				if l >= 0 {
					row[i] = decode(res.oids[i], string(body[:l]))
					body = body[l:]
				}
			}
			res.rows = append(res.rows, row)
		case 'C':
			f := strings.Fields(strings.TrimRight(string(body), "\x00"))
			if len(f) > 0 {
				res.n, _ = strconv.ParseInt(f[len(f)-1], 10, 64)
			}
		}
	}
}

func decode(oid uint32, s string) driver.Value {
	switch oid {
	case 16:
		return s == "t"
	case 20, 21, 23:
		v, _ := strconv.ParseInt(s, 10, 64)
		return v
	case 700, 701:
		v, _ := strconv.ParseFloat(s, 64)
		return v
	case 1184:
		for _, f := range []string{"2006-01-02 15:04:05.999999-07", "2006-01-02 15:04:05.999999-07:00"} {
			if t, err := time.Parse(f, s); err == nil {
				return t
			}
		}
	}
	return []byte(s)
}

func (c *conn) QueryContext(ctx context.Context, q string, a []driver.NamedValue) (driver.Rows, error) {
	r, err := c.query(ctx, q, a)
	if err != nil {
		return nil, err
	}
	return &rows{res: r}, nil
}

func (c *conn) ExecContext(ctx context.Context, q string, a []driver.NamedValue) (driver.Result, error) {
	r, err := c.query(ctx, q, a)
	if err != nil {
		return nil, err
	}
	return driver.RowsAffected(r.n), nil
}

func (c *conn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("pgwire: use QueryContext or ExecContext")
}
func (c *conn) Close() error  { return c.c.Close() }
func (c *conn) IsValid() bool { return !c.broken }
func (c *conn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}
func (c *conn) BeginTx(ctx context.Context, _ driver.TxOptions) (driver.Tx, error) {
	_, err := c.query(ctx, "BEGIN", nil)
	return tx{c}, err
}

type tx struct{ c *conn }

func (t tx) Commit() error {
	_, err := t.c.query(context.Background(), "COMMIT", nil)
	return err
}
func (t tx) Rollback() error {
	_, err := t.c.query(context.Background(), "ROLLBACK", nil)
	return err
}

type rows struct {
	res *result
	i   int
}

func (r *rows) Columns() []string { return r.res.cols }
func (r *rows) Close() error      { return nil }
func (r *rows) Next(dst []driver.Value) error {
	if r.i >= len(r.res.rows) {
		return io.EOF
	}
	copy(dst, r.res.rows[r.i])
	r.i++
	return nil
}
