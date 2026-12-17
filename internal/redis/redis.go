// Package redis is a minimal RESP client: one connection per command, which is
// enough for queueing and rate limiting at this stage.
package redis

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"time"
)

type Client struct{ Addr string }

// Do sends one command and returns string, int64, []any or nil.
func (c Client) Do(ctx context.Context, args ...string) (any, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", c.Addr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(15 * time.Second))
	out := fmt.Appendf(nil, "*%d\r\n", len(args))
	for _, a := range args {
		out = fmt.Appendf(out, "$%d\r\n%s\r\n", len(a), a)
	}
	if _, err := conn.Write(out); err != nil {
		return nil, err
	}
	return read(bufio.NewReader(conn))
}

func read(r *bufio.Reader) (any, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	if len(line) < 3 {
		return nil, errors.New("redis: short reply")
	}
	v := line[1 : len(line)-2]
	switch line[0] {
	case '+':
		return v, nil
	case '-':
		return nil, errors.New("redis: " + v)
	case ':':
		return strconv.ParseInt(v, 10, 64)
	case '$':
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return nil, err
		}
		b := make([]byte, n+2)
		if _, err := io.ReadFull(r, b); err != nil {
			return nil, err
		}
		return string(b[:n]), nil
	case '*':
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return nil, err
		}
		a := make([]any, n)
		for i := range a {
			if a[i], err = read(r); err != nil {
				return nil, err
			}
		}
		return a, nil
	}
	return nil, errors.New("redis: unknown reply")
}

// Allow is a fixed-window rate limit.
func (c Client) Allow(ctx context.Context, key string, limit int64, window time.Duration) (bool, error) {
	v, err := c.Do(ctx, "INCR", key)
	if err != nil {
		return false, err
	}
	n, _ := v.(int64)
	if n == 1 {
		if _, err := c.Do(ctx, "EXPIRE", key, strconv.Itoa(int(window.Seconds()))); err != nil {
			return false, err
		}
	}
	return n <= limit, nil
}
