package sandbox

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"goforge/internal/language"
)

// Local mode runs programs directly on this machine with NO isolation: no
// network block, no memory limit, no filesystem restrictions. Only the timeout
// and output cap still apply. It exists so one person can try the product on a
// laptop without Docker. Never use it for anyone else's code.
const LocalAck = "I-understand-this-is-not-a-sandbox"

func LocalMode() bool { return os.Getenv("SANDBOX_MODE") == "local" }

func startLocal() (*Box, error) {
	if os.Getenv("LOCAL_UNSAFE_OK") != LocalAck {
		return nil, errors.New("SANDBOX_MODE=local runs code without isolation; set LOCAL_UNSAFE_OK=" + LocalAck + " to accept that on a machine only you use")
	}
	// Not the system temp folder: the Go tool ignores go.mod files there.
	base, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	base = filepath.Join(base, "goforge-local")
	if err := os.MkdirAll(base, 0o700); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(base, "job-")
	if err != nil {
		return nil, err
	}
	return &Box{name: dir, local: dir}, nil
}

func (b *Box) putLocal(files []language.File) error {
	for _, f := range files {
		p := filepath.Join(b.local, filepath.FromSlash(f.Name))
		if !strings.HasPrefix(p, b.local+string(filepath.Separator)) {
			return errors.New("invalid path")
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(f.Content), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func typesDir() string {
	if d := os.Getenv("LOCAL_TYPES_DIR"); d != "" {
		return d
	}
	d, _ := filepath.Abs("apps/web/node_modules/@types")
	return d
}

func program(name string) string {
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	if name == "tsc" { // installed with the web app
		if d, err := filepath.Abs("apps/web/node_modules/.bin/tsc"); err == nil {
			return d
		}
	}
	return name
}

func (b *Box) execLocal(ctx context.Context, argv []string, stdin string, timeout time.Duration) (Result, error) {
	// The container-only steps (linking the prewarmed Go cache) do not apply.
	if (argv[0] == "cp" || argv[0] == "rm") && strings.Contains(strings.Join(argv, " "), "gocache") {
		return Result{}, nil
	}
	args := make([]string, len(argv))
	for i, a := range argv {
		a = strings.ReplaceAll(a, "/work/", b.local+"/")
		if a == "/opt/types/node_modules/@types" {
			a = typesDir()
		}
		args[i] = a
	}
	cache, _ := os.UserCacheDir()
	cmd := exec.Command(program(args[0]), args[1:]...)
	cmd.Dir = b.local
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME"), "TMPDIR=" + os.TempDir(), "GOCACHE=" + filepath.Join(cache, "go-build"),
		"GOFLAGS=-mod=mod", "GOPROXY=off", "GOTOOLCHAIN=local", "CGO_ENABLED=0", "GOTELEMETRY=off", "PYTHONUNBUFFERED=1"}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	kill := func() {
		if cmd.Process != nil {
			syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
	}
	out, errOut := &capped{kill: kill}, &capped{kill: kill}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = io.Reader(strings.NewReader(stdin)), out, errOut
	start := time.Now()
	if err := cmd.Start(); err != nil {
		return Result{ExitCode: 127, Stderr: fmt.Sprintf("cannot start %s: %v (is it installed?)", args[0], err)}, nil
	}
	done := make(chan struct{})
	tctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	go func() {
		select {
		case <-tctx.Done():
			kill()
		case <-done:
		}
	}()
	err := cmd.Wait()
	close(done)
	kill() // stragglers in the same process group
	// Report paths as the container would, so diagnostics parse the same way.
	show := func(s string) string { return strings.ReplaceAll(s, b.local+"/", "/work/") }
	r := Result{Stdout: show(out.buf.String()), Stderr: show(errOut.buf.String()), Duration: time.Since(start), OutputExceeded: out.exceeded || errOut.exceeded}
	r.TimedOut = !r.OutputExceeded && errors.Is(tctx.Err(), context.DeadlineExceeded)
	if r.TimedOut || r.OutputExceeded || ctx.Err() != nil {
		b.Close()
		r.ExitCode = -1
		return r, ctx.Err()
	}
	var ee interface{ ExitCode() int }
	if errors.As(err, &ee) {
		r.ExitCode = ee.ExitCode()
	} else if err != nil {
		return r, err
	}
	return r, nil
}
