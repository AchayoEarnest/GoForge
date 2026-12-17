package judge

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"goforge/internal/language"
)

func TestEqual(t *testing.T) {
	if !Equal("", "1 \r\n2\n\n", "1\n2") || Equal("", "12", "1 2") {
		t.Fatal("line comparison")
	}
	if !Equal("float", "0.33333333", "0.333333333333") || Equal("float", "nan", "1") {
		t.Fatal("float comparison")
	}
}

// Integration tests run real programs: SANDBOX_TESTS=1 go test ./internal/judge
func run(t *testing.T, lang, file, src, stdin string) Outcome {
	t.Helper()
	if os.Getenv("SANDBOX_TESTS") == "" {
		t.Skip("set SANDBOX_TESTS=1 (needs Docker and runtime images)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	o, err := Execute(ctx, Request{Kind: "run", Language: lang, Stdin: stdin, TimeLimit: 5 * time.Second,
		Files: []language.File{{Name: file, Content: src}}})
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestLanguages(t *testing.T) {
	cases := []struct{ lang, file, ok, bad, crash string }{
		{"go", "main.go", "package main\nimport \"fmt\"\nfunc main(){var s string; fmt.Scan(&s); fmt.Println(\"hi\",s)}",
			"package main\nfunc main(){ x := }", "package main\nfunc main(){var a []int; i:=3; _ = a[i]}"},
		{"python", "main.py", "print('hi', input())", "def f(:\n", "[][3]"},
		{"javascript", "main.js", "console.log('hi', require('fs').readFileSync(0,'utf8').trim())", "let = ;", "null.x"},
		{"typescript", "main.ts", "import {readFileSync} from 'fs';\nconst s: string = readFileSync(0,'utf8').trim(); console.log('hi', s)",
			"const n: number = 'x';", "throw new Error('boom')"},
	}
	for _, c := range cases {
		t.Run(c.lang, func(t *testing.T) {
			if o := run(t, c.lang, c.file, c.ok, "bob\n"); o.Verdict != "completed" || o.Stdout != "hi bob\n" {
				t.Fatalf("ok: %+v", o)
			}
			if o := run(t, c.lang, c.file, c.bad, ""); o.Verdict != "compile_error" || len(o.Diagnostics) == 0 || o.Diagnostics[0].Line == 0 {
				t.Fatalf("bad: %+v", o)
			}
			if o := run(t, c.lang, c.file, c.crash, ""); o.Verdict != "runtime_error" {
				t.Fatalf("crash: %+v", o)
			}
		})
	}
}

func TestContainment(t *testing.T) {
	cases := map[string]struct{ src, verdict, contains string }{
		"infinite loop":    {"while True: pass", "time_limit_exceeded", ""},
		"memory bomb":      {"x=[]\nwhile True: x.append(bytearray(10**7))", "memory_limit_exceeded", ""},
		"output flood":     {"while True: print('A'*1000)", "output_limit_exceeded", ""},
		"network":          {"import socket\ntry:\n socket.create_connection(('1.1.1.1',80),2); print('LEAK')\nexcept OSError: print('blocked')", "completed", "blocked"},
		"read-only rootfs": {"try:\n open('/usr/x','w'); print('LEAK')\nexcept OSError: print('blocked')", "completed", "blocked"},
		"unprivileged":     {"import os\nprint(os.getuid(), open('/proc/self/status').read().split('CapEff:')[1].split()[0])", "completed", "65534 0000000000000000"},
		"no secrets":       {"import os\nprint([k for k in os.environ if 'DATABASE' in k or 'REDIS' in k])", "completed", "[]"},
		"fork bomb":        {"import os,time\nn=0\ntry:\n while n<1000:\n  if os.fork()==0:\n   time.sleep(3); os._exit(0)\n  n+=1\nexcept OSError: pass\nprint('capped' if n<200 else 'LEAK')", "completed", "capped"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			o := run(t, "python", "main.py", c.src, "")
			if o.Verdict != c.verdict || !strings.Contains(o.Stdout, c.contains) || strings.Contains(o.Stdout, "LEAK") {
				t.Fatalf("verdict=%s stdout=%.200q stderr=%.300q", o.Verdict, o.Stdout, o.Stderr)
			}
		})
	}
}

func TestHiddenTestsAndConcurrency(t *testing.T) {
	if os.Getenv("SANDBOX_TESTS") == "" {
		t.Skip("set SANDBOX_TESTS=1")
	}
	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			o, err := Execute(context.Background(), Request{Kind: "submit", Language: "python", TimeLimit: 5 * time.Second,
				Files: []language.File{{Name: "main.py", Content: "s=input()\nprint(s)\nif s=='secret': raise Exception(s)"}},
				Tests: []Test{{Input: "a", Expected: "a"}, {Input: "secret", Expected: "secret", Hidden: true}}})
			if err != nil || o.Passed != 1 || o.Verdict != "runtime_error" {
				t.Errorf("%v %+v", err, o)
				return
			}
			if h := o.Tests[1]; h.Input+h.Actual+h.Expected+o.Stderr != "" || len(o.Diagnostics) != 0 {
				t.Errorf("hidden data leaked: %+v", o)
			}
		}()
	}
	wg.Wait()
}
