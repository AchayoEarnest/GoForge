// Package sandbox runs untrusted programs in a locked-down, single-use Docker
// container. Expected test outputs never enter the container.
package sandbox

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"goforge/internal/language"
)

const OutputLimit = 64 << 10

type Result struct {
	Stdout, Stderr string
	ExitCode       int
	TimedOut       bool
	OutputExceeded bool
	Duration       time.Duration
}

type Box struct {
	name  string
	local string // set in unsandboxed local mode
	once  sync.Once
}

var env = []string{"HOME=/tmp", "GOCACHE=/tmp/gocache", "GOPATH=/tmp/gopath", "GOTMPDIR=/tmp", "GOTOOLCHAIN=local",
	"CGO_ENABLED=0", "GOFLAGS=-mod=mod", "GOPROXY=off", "GOTELEMETRY=off", "PYTHONUNBUFFERED=1"}

// Start creates an idle container. The caller must Close it.
// lifetime bounds how long the container survives even if the worker dies.
func Start(ctx context.Context, image string, memoryMB int, lifetime time.Duration) (*Box, error) {
	if LocalMode() {
		return startLocal()
	}
	b := make([]byte, 8)
	rand.Read(b)
	box := &Box{name: "gf-job-" + hex.EncodeToString(b)}
	mem := strconv.Itoa(memoryMB) + "m"
	args := []string{"run", "-d", "--rm", "--name", box.name, "--label", "goforge.job=1",
		"--network", "none", "--read-only", "--user", "65534:65534",
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges",
		"--memory", mem, "--memory-swap", mem, "--cpus", "1", "--pids-limit", "128",
		"--ulimit", "nofile=256:256", "--ulimit", "fsize=33554432", "--ulimit", "core=0",
		"--tmpfs", "/work:rw,exec,nosuid,nodev,size=64m,mode=1777",
		"--tmpfs", "/tmp:rw,exec,nosuid,nodev,size=128m,mode=1777",
		"--workdir", "/work", "--log-driver", "none", "--pull", "never"}
	if rt := os.Getenv("SANDBOX_RUNTIME"); rt != "" { // e.g. runsc for gVisor
		args = append(args, "--runtime", rt)
	}
	for _, e := range env {
		args = append(args, "--env", e)
	}
	args = append(args, image, "sleep", strconv.Itoa(int(lifetime.Seconds())))
	cmd := exec.CommandContext(ctx, "docker", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		box.Close()
		return nil, fmt.Errorf("start sandbox: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return box, nil
}

func (b *Box) Close() {
	b.once.Do(func() {
		if b.local != "" {
			os.RemoveAll(b.local)
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		exec.CommandContext(ctx, "docker", "rm", "-f", b.name).Run()
	})
}

// Put streams source files into the container's temporary work directory.
func (b *Box) Put(ctx context.Context, files []language.File) error {
	if b.local != "" {
		return b.putLocal(files)
	}
	var buf bytes.Buffer
	w := tar.NewWriter(&buf)
	dirs := map[string]bool{}
	for _, f := range files {
		parts := strings.Split(f.Name, "/")
		for i := 1; i < len(parts); i++ {
			d := strings.Join(parts[:i], "/") + "/"
			if !dirs[d] {
				dirs[d] = true
				if err := w.WriteHeader(&tar.Header{Name: d, Typeflag: tar.TypeDir, Mode: 0o777}); err != nil {
					return err
				}
			}
		}
		if err := w.WriteHeader(&tar.Header{Name: f.Name, Mode: 0o666, Size: int64(len(f.Content))}); err != nil {
			return err
		}
		if _, err := w.Write([]byte(f.Content)); err != nil {
			return err
		}
	}
	if err := w.Close(); err != nil {
		return err
	}
	r, err := b.Exec(ctx, []string{"tar", "-xf", "-", "--no-same-owner", "--no-overwrite-dir", "-C", "/work"}, buf.String(), 15*time.Second)
	if err != nil {
		return err
	}
	if r.ExitCode != 0 {
		return errors.New("copy sources: " + r.Stderr)
	}
	return nil
}

type capped struct {
	buf      bytes.Buffer
	exceeded bool
	kill     func()
}

func (c *capped) Write(p []byte) (int, error) {
	if room := OutputLimit - c.buf.Len(); len(p) > room {
		c.buf.Write(p[:room])
		if !c.exceeded {
			c.exceeded = true
			c.kill()
		}
	} else {
		c.buf.Write(p)
	}
	return len(p), nil
}

// Exec runs one command. On timeout or excess output the container is removed,
// which kills every process in it; the Box cannot be used afterwards.
func (b *Box) Exec(ctx context.Context, argv []string, stdin string, timeout time.Duration) (Result, error) {
	if b.local != "" {
		return b.execLocal(ctx, argv, stdin, timeout)
	}
	tctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(tctx, "docker", append([]string{"exec", "-i", b.name}, argv...)...)
	out, errOut := &capped{kill: cancel}, &capped{kill: cancel}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = io.Reader(strings.NewReader(stdin)), out, errOut
	cmd.WaitDelay = 2 * time.Second
	start := time.Now()
	err := cmd.Run()
	r := Result{Stdout: out.buf.String(), Stderr: errOut.buf.String(), Duration: time.Since(start),
		OutputExceeded: out.exceeded || errOut.exceeded}
	r.TimedOut = !r.OutputExceeded && errors.Is(tctx.Err(), context.DeadlineExceeded)
	if r.TimedOut || r.OutputExceeded || ctx.Err() != nil {
		b.Close()
		r.ExitCode = -1
		return r, ctx.Err()
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		r.ExitCode = ee.ExitCode()
	} else if err != nil {
		return r, err
	}
	return r, nil
}
