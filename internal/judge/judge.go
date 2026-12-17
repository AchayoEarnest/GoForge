// Package judge turns sandbox runs into server-authoritative verdicts.
package judge

import (
	"context"
	"math"
	"strconv"
	"strings"
	"time"

	"goforge/internal/language"
	"goforge/internal/sandbox"
)

type Test struct {
	Input, Expected string
	Hidden          bool
}

type Request struct {
	Kind      string // run, submit or format
	Language  string
	Files     []language.File
	Stdin     string
	Tests     []Test
	Checker   string // lines (default) or float
	TimeLimit time.Duration
}

type TestResult struct {
	Index    int    `json:"index"`
	Hidden   bool   `json:"hidden"`
	Verdict  string `json:"verdict"`
	TimeMS   int64  `json:"timeMs"`
	Input    string `json:"input,omitempty"`
	Expected string `json:"expected,omitempty"`
	Actual   string `json:"actual,omitempty"`
}

type Outcome struct {
	Verdict     string                `json:"verdict"`
	Stdout      string                `json:"stdout"`
	Stderr      string                `json:"stderr"`
	ExitCode    int                   `json:"exitCode"`
	TimeMS      int64                 `json:"timeMs"`
	Diagnostics []language.Diagnostic `json:"diagnostics"`
	Tests       []TestResult          `json:"tests,omitempty"`
	Passed      int                   `json:"passed"`
	Total       int                   `json:"total"`
	Formatted   string                `json:"formatted,omitempty"`
}

func classify(r sandbox.Result) string {
	switch {
	case r.TimedOut:
		return "time_limit_exceeded"
	case r.OutputExceeded:
		return "output_limit_exceeded"
	case r.ExitCode == 137:
		return "memory_limit_exceeded"
	case r.ExitCode != 0:
		return "runtime_error"
	}
	return "accepted"
}

// Equal compares program output, ignoring trailing whitespace and newlines.
func Equal(checker, got, want string) bool {
	norm := func(s string) []string {
		lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
		for i := range lines {
			lines[i] = strings.TrimRight(lines[i], " \t")
		}
		for len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
		return lines
	}
	if checker == "float" {
		a, b := strings.Fields(got), strings.Fields(want)
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			x, e1 := strconv.ParseFloat(a[i], 64)
			y, e2 := strconv.ParseFloat(b[i], 64)
			if e1 != nil || e2 != nil {
				if a[i] != b[i] {
					return false
				}
			} else if !(math.Abs(x-y) <= 1e-6*math.Max(1, math.Abs(y))) {
				return false
			}
		}
		return true
	}
	a, b := norm(got), norm(want)
	return strings.Join(a, "\n") == strings.Join(b, "\n")
}

// Execute returns an error only for infrastructure failures or cancellation.
func Execute(ctx context.Context, req Request) (Outcome, error) {
	out := Outcome{Diagnostics: []language.Diagnostic{}}
	a, ok := language.Get(req.Language)
	if !ok {
		out.Verdict = "unsupported_language"
		return out, nil
	}
	info := a.Info()
	// Room for every compile step and test to use its full time limit.
	lifetime := 90*time.Second + time.Duration(max(len(req.Tests), 1))*(req.TimeLimit+2*time.Second)
	box, err := sandbox.Start(ctx, info.Image, info.MemoryMB, lifetime)
	if err != nil {
		return out, err
	}
	defer box.Close()

	if req.Kind == "format" {
		cmd := a.Format()
		if cmd == nil || len(req.Files) != 1 {
			out.Verdict = "unsupported"
			return out, nil
		}
		r, err := box.Exec(ctx, cmd, req.Files[0].Content, 10*time.Second)
		if err != nil {
			return out, err
		}
		out.Verdict, out.Formatted, out.Stderr, out.ExitCode = "completed", r.Stdout, r.Stderr, r.ExitCode
		if r.ExitCode != 0 {
			out.Verdict, out.Formatted = "compile_error", ""
		}
		return out, nil
	}

	files := a.Prepare(req.Files)
	if err := box.Put(ctx, files); err != nil {
		return out, err
	}
	for _, cmd := range a.Compile(req.Files) {
		r, err := box.Exec(ctx, cmd, "", 30*time.Second)
		if err != nil {
			return out, err
		}
		if r.TimedOut || r.ExitCode != 0 {
			text := r.Stderr + r.Stdout
			out.Verdict, out.Stderr, out.ExitCode, out.Total = "compile_error", text, r.ExitCode, len(req.Tests)
			out.Diagnostics = a.Diagnose(text, true)
			return out, nil
		}
	}

	if req.Kind == "run" {
		r, err := box.Exec(ctx, a.Run(), req.Stdin, req.TimeLimit)
		if err != nil {
			return out, err
		}
		out.Verdict, out.Stdout, out.Stderr, out.ExitCode, out.TimeMS = classify(r), r.Stdout, r.Stderr, r.ExitCode, r.Duration.Milliseconds()
		if out.Verdict == "accepted" {
			out.Verdict = "completed"
		}
		if out.Verdict == "runtime_error" {
			out.Diagnostics = a.Diagnose(r.Stderr, false)
		}
		return out, nil
	}

	out.Total, out.Verdict = len(req.Tests), "accepted"
	dead := false
	for i, t := range req.Tests {
		tr := TestResult{Index: i + 1, Hidden: t.Hidden, Verdict: "not_run"}
		if !dead {
			r, err := box.Exec(ctx, a.Run(), t.Input, req.TimeLimit)
			if err != nil {
				return out, err
			}
			tr.TimeMS, tr.Verdict = r.Duration.Milliseconds(), classify(r)
			dead = r.TimedOut || r.OutputExceeded
			if tr.Verdict == "accepted" && !Equal(req.Checker, r.Stdout, t.Expected) {
				tr.Verdict = "wrong_answer"
			}
			out.TimeMS = max(out.TimeMS, tr.TimeMS)
			// Hidden tests reveal the verdict only: no input, output or trace.
			if !t.Hidden {
				tr.Input, tr.Expected, tr.Actual = t.Input, t.Expected, r.Stdout
				if tr.Verdict == "runtime_error" && len(out.Diagnostics) == 0 {
					out.Stderr, out.Diagnostics = r.Stderr, a.Diagnose(r.Stderr, false)
				}
			}
		}
		if tr.Verdict == "accepted" {
			out.Passed++
		} else if out.Verdict == "accepted" {
			out.Verdict = tr.Verdict
		}
		out.Tests = append(out.Tests, tr)
	}
	return out, nil
}
