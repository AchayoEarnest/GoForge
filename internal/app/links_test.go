package app

import "testing"

// Every challenge a lesson points to must exist, and every course must be well formed.
func TestCourseLinks(t *testing.T) {
	challenges, err := SeedChallenges()
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, c := range challenges {
		known[c.Slug] = true
	}
	courses, err := SeedCourses()
	if err != nil {
		t.Fatal(err)
	}
	slugs := map[string]bool{}
	linked := map[string]bool{}
	for _, c := range courses {
		if slugs[c.Slug] {
			t.Errorf("duplicate course %s", c.Slug)
		}
		slugs[c.Slug] = true
		switch c.Level {
		case "beginner", "intermediate", "advanced":
		default:
			t.Errorf("%s: bad level %q", c.Slug, c.Level)
		}
		seen := map[string]bool{}
		for _, l := range c.Lessons {
			if seen[l.Slug] {
				t.Errorf("%s: duplicate lesson %s", c.Slug, l.Slug)
			}
			seen[l.Slug] = true
			if len(l.Quiz) < 2 {
				t.Errorf("%s/%s: needs at least two quiz questions", c.Slug, l.Slug)
			}
			for _, q := range l.Quiz {
				if q.Answer < 0 || q.Answer >= len(q.Options) {
					t.Errorf("%s/%s: answer out of range", c.Slug, l.Slug)
				}
			}
			for _, slug := range append([]string{l.Challenge}, l.More...) {
				if slug == "" {
					continue
				}
				if !known[slug] {
					t.Errorf("%s/%s: unknown challenge %q", c.Slug, l.Slug, slug)
				}
				linked[slug] = true
			}
		}
	}
	for slug := range known {
		if !linked[slug] {
			t.Logf("challenge %s is not linked from any lesson", slug)
		}
	}
}
