package judge_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"goforge/internal/app"
	"goforge/internal/judge"
	"goforge/internal/language"
)

// Every lesson example must really produce the output the lesson claims.
func TestLessonExamples(t *testing.T) {
	if os.Getenv("SANDBOX_TESTS") == "" {
		t.Skip("set SANDBOX_TESTS=1")
	}
	courses, err := app.SeedCourses()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range courses {
		a, ok := language.Get(c.Language)
		if !ok {
			t.Fatal("unknown language ", c.Language)
		}
		for _, l := range c.Lessons {
			o, err := judge.Execute(context.Background(), judge.Request{Kind: "run", Language: c.Language, TimeLimit: 5 * time.Second,
				Files: []language.File{{Name: a.Info().EntryFile, Content: l.Example}}})
			if err != nil || o.Verdict != "completed" || o.Stdout != l.Output {
				t.Errorf("%s/%s: %v %s %q %s", c.Slug, l.Slug, err, o.Verdict, o.Stdout, o.Stderr)
			}
		}
	}
}

// The code a learner starts with must run as it is.
func TestStarters(t *testing.T) {
	if os.Getenv("SANDBOX_TESTS") == "" {
		t.Skip("set SANDBOX_TESTS=1")
	}
	check := func(label, lang, src, stdin string) {
		a, _ := language.Get(lang)
		o, err := judge.Execute(context.Background(), judge.Request{Kind: "run", Language: lang, Stdin: stdin, TimeLimit: 5 * time.Second,
			Files: []language.File{{Name: a.Info().EntryFile, Content: src}}})
		if err != nil || o.Verdict != "completed" {
			t.Errorf("%s %s: %v %s %s", label, lang, err, o.Verdict, o.Stderr)
		}
	}
	for _, a := range language.All() {
		check("playground", a.Info().ID, a.Info().Starter, "")
	}
	challenges, err := app.SeedChallenges()
	if err != nil {
		t.Fatal(err)
	}
	var body struct{ Starters map[string]string }
	// All challenges share one set of starters.
	if err := json.Unmarshal(challenges[0].Body, &body); err != nil {
		t.Fatal(err)
	}
	for lang, src := range body.Starters {
		check("challenge", lang, src, "1 2\n")
	}
}
