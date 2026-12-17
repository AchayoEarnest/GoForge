package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"goforge/internal/app"
	"goforge/internal/httpapi"
)

type client struct {
	t    *testing.T
	base string
	http *http.Client
}

func (c client) call(method, path string, body any, want int) map[string]any {
	c.t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, c.base+path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	var out any
	json.NewDecoder(res.Body).Decode(&out)
	if res.StatusCode != want {
		c.t.Fatalf("%s %s: got %d want %d: %v", method, path, res.StatusCode, want, out)
	}
	if list, ok := out.([]any); ok {
		return map[string]any{"list": list}
	}
	m, _ := out.(map[string]any)
	return m
}

// End to end: TEST_DATABASE_URL=... SANDBOX_TESTS=1 go test ./internal/httpapi
// The database is wiped.
func TestWorkflows(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" || os.Getenv("SANDBOX_TESTS") == "" {
		t.Skip("set TEST_DATABASE_URL and SANDBOX_TESTS=1")
	}
	t.Setenv("DATABASE_URL", dsn)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a, err := app.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"DROP SCHEMA public CASCADE", "CREATE SCHEMA public"} {
		if _, err := a.DB.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	a.Redis.Do(ctx, "FLUSHDB")
	if err := a.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := a.Migrate(ctx); err != nil {
		t.Fatal("migrations are not idempotent: ", err)
	}
	if err := a.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	go func() {
		for ctx.Err() == nil {
			v, _ := a.Redis.Do(ctx, "BRPOP", app.Queue, "1")
			if item, ok := v.([]any); ok {
				id, _ := strconv.ParseInt(item[1].(string), 10, 64)
				if err := a.Process(ctx, id); err != nil {
					t.Error(err)
				}
			}
		}
	}()
	srv := httptest.NewServer(httpapi.New(a, httpapi.Config{Origin: "http://web.test", ShowDevLinks: true}))
	defer srv.Close()
	newClient := func() client {
		jar, _ := cookiejar.New(nil)
		return client{t, srv.URL, &http.Client{Jar: jar}}
	}
	signUp := func(email string) client {
		c := newClient()
		creds := map[string]string{"email": email, "password": "correct-horse-battery", "name": "Amina"}
		r := c.call("POST", "/api/v1/auth/register", creds, 200)
		login := map[string]string{"email": email, "password": "correct-horse-battery"}
		c.call("POST", "/api/v1/auth/login", login, 403)
		_, tok, _ := strings.Cut(r["devLink"].(string), "token=")
		c.call("POST", "/api/v1/auth/verify", map[string]string{"token": tok}, 200)
		c.call("POST", "/api/v1/auth/verify", map[string]string{"token": tok}, 400)
		c.call("POST", "/api/v1/auth/login", login, 200)
		return c
	}
	wait := func(c client, job map[string]any) (string, map[string]any) {
		t.Helper()
		path := "/api/v1/executions/" + strconv.Itoa(int(job["jobId"].(float64)))
		for range 600 {
			r := c.call("GET", path, nil, 200)
			if s := r["status"].(string); s != "queued" && s != "running" {
				res, _ := r["result"].(map[string]any)
				return s, res
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Fatal("job did not finish")
		return "", nil
	}
	code := func(lang, src string) map[string]any {
		file := map[string]string{"go": "main.go", "python": "main.py", "javascript": "main.js", "typescript": "main.ts"}[lang]
		return map[string]any{"language": lang, "files": []map[string]string{{"name": file, "content": src}}}
	}

	newClient().call("GET", "/api/v1/challenges", nil, 401)
	amina := signUp("amina@example.com")
	dash := func() map[string]any { return amina.call("GET", "/api/v1/student/dashboard", nil, 200) }

	// A wrong answer earns nothing and hides hidden test data.
	_, res := wait(amina, amina.call("POST", "/api/v1/challenges/sum-two-numbers/submit", code("python", "print(5)"), 200))
	if res["verdict"] != "wrong_answer" || dash()["xp"].(float64) != 0 {
		t.Fatalf("wrong answer: %v", res)
	}
	if b, _ := json.Marshal(res["tests"].([]any)[2]); strings.Contains(string(b), "input") {
		t.Fatalf("hidden test leaked: %s", b)
	}

	// Every reference solution passes the real judge, and XP is awarded once.
	seeds, err := app.SeedChallenges()
	if err != nil {
		t.Fatal(err)
	}
	wantXP := 0
	for _, ch := range seeds {
		wantXP += ch.XP
		for _, lang := range []string{"go", "python", "javascript", "typescript"} {
			a.Redis.Do(ctx, "FLUSHDB") // reset the rate limit between bulk runs
			_, res := wait(amina, amina.call("POST", "/api/v1/challenges/"+ch.Slug+"/submit", code(lang, ch.Solutions[lang]), 200))
			if res["verdict"] != "accepted" {
				t.Errorf("%s/%s: %v %v", ch.Slug, lang, res["verdict"], res["stderr"])
			}
		}
	}
	d := dash()
	if int(d["xp"].(float64)) != wantXP || d["currentStreak"].(float64) != 1 {
		t.Fatalf("xp=%v want %d streak=%v", d["xp"], wantXP, d["currentStreak"])
	}
	for _, b := range d["achievements"].([]any) {
		m := b.(map[string]any)
		if m["id"] != "streak_7" && m["id"] != "first_program" && m["id"] != "course_complete" && m["earned"] != true {
			t.Errorf("achievement not unlocked: %v", m["id"])
		}
	}

	// Lessons: answers stay on the server, XP once, all lessons finish a course.
	courses, err := app.SeedCourses()
	if err != nil {
		t.Fatal(err)
	}
	course := courses[0]
	before := int(dash()["xp"].(float64))
	for i, l := range course.Lessons {
		a.Redis.Do(ctx, "FLUSHDB")
		path := "/api/v1/courses/" + course.Slug + "/lessons/" + l.Slug
		shown, _ := json.Marshal(amina.call("GET", path, nil, 200))
		if strings.Contains(string(shown), `"answer"`) || strings.Contains(string(shown), l.Quiz[0].Explanation) {
			t.Fatalf("quiz answers exposed: %s", shown)
		}
		right, wrong := []int{}, []int{}
		for _, q := range l.Quiz {
			right, wrong = append(right, q.Answer), append(wrong, (q.Answer+1)%len(q.Options))
		}
		amina.call("POST", path+"/quiz", map[string]any{"answers": right[:1]}, 400)
		r := amina.call("POST", path+"/quiz", map[string]any{"answers": wrong}, 200)
		if b, _ := json.Marshal(r); r["passed"] != false || strings.Contains(string(b), "explanation") {
			t.Fatalf("wrong answers: %s", b)
		}
		if r = amina.call("POST", path+"/quiz", map[string]any{"answers": right}, 200); r["passed"] != true || r["xpAwarded"].(float64) != app.LessonXP {
			t.Fatalf("lesson %d: %v", i, r)
		}
		if r = amina.call("POST", path+"/quiz", map[string]any{"answers": right}, 200); r["xpAwarded"].(float64) != 0 {
			t.Fatal("lesson rewarded twice")
		}
	}
	d = dash()
	if got := int(d["xp"].(float64)) - before; got != app.LessonXP*len(course.Lessons) {
		t.Fatalf("lesson xp %d", got)
	}
	if done := d["courses"].([]any)[0].(map[string]any); done["completed"] != done["lessons"] {
		t.Fatalf("course progress: %v", done)
	}
	for _, b := range d["achievements"].([]any) {
		if m := b.(map[string]any); m["id"] == "course_complete" && m["earned"] != true {
			t.Fatal("course achievement missing")
		}
	}
	// Lessons are not counted as solved challenges, and users can opt out.
	board := amina.call("GET", "/api/v1/leaderboard", nil, 200)["list"].([]any)
	if int(board[0].(map[string]any)["solved"].(float64)) != len(seeds) {
		t.Fatalf("leaderboard: %v", board)
	}
	amina.call("POST", "/api/v1/student/preferences", map[string]any{"showOnLeaderboard": false}, 200)
	if n := len(amina.call("GET", "/api/v1/leaderboard", nil, 200)["list"].([]any)); n != 0 {
		t.Fatal("opted-out user still listed")
	}

	// Ownership, path traversal, unknown fields, CSRF and roles.
	other := signUp("brian@example.com")
	job := amina.call("POST", "/api/v1/code/run", code("python", "print(1)"), 200)
	wait(amina, job)
	other.call("GET", "/api/v1/executions/"+strconv.Itoa(int(job["jobId"].(float64))), nil, 404)
	evil := code("python", "print(1)")
	evil["files"] = []map[string]string{{"name": "main.py", "content": ""}, {"name": "../x.py", "content": ""}}
	amina.call("POST", "/api/v1/code/run", evil, 400)
	evil = code("python", "print(1)")
	evil["memoryMB"] = 99999
	amina.call("POST", "/api/v1/code/run", evil, 400)
	amina.call("GET", "/api/v1/admin/analytics", nil, 403)
	req, _ := http.NewRequest("POST", srv.URL+"/api/v1/auth/logout", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://evil.test")
	if r, err := amina.http.Do(req); err != nil || r.StatusCode != 403 {
		t.Fatal("cross-origin write was accepted")
	}

	// Idempotency, cancellation and the per-user concurrency cap.
	a.Redis.Do(ctx, "FLUSHDB")
	slow := code("python", "while True: pass")
	slow["idempotencyKey"] = "k1"
	first := amina.call("POST", "/api/v1/code/run", slow, 200)
	if amina.call("POST", "/api/v1/code/run", slow, 200)["jobId"] != first["jobId"] {
		t.Fatal("idempotency key created a second job")
	}
	amina.call("POST", "/api/v1/code/run", code("python", "print(1)"), 200)
	amina.call("POST", "/api/v1/code/run", code("python", "print(1)"), 429)
	amina.call("POST", "/api/v1/executions/"+strconv.Itoa(int(first["jobId"].(float64)))+"/cancel", map[string]any{}, 200)
	if status, _ := wait(amina, first); status != "cancelled" {
		t.Fatal("not cancelled: ", status)
	}

	// Institutions: tenant isolation, assignments, review, certificates.
	head, teacher, outsider := signUp("head@example.com"), signUp("teacher@example.com"), signUp("outsider@example.com")
	a.Redis.Do(ctx, "FLUSHDB")
	orgID := strconv.Itoa(int(head.call("POST", "/api/v1/organizations", map[string]string{"name": "Kilimani Code School"}, 200)["id"].(float64)))
	staff := head.call("GET", "/api/v1/organizations", nil, 200)["organizations"].([]any)[0].(map[string]any)["staffCode"].(string)
	teacher.call("POST", "/api/v1/join", map[string]string{"code": staff}, 200)
	classID := strconv.Itoa(int(teacher.call("POST", "/api/v1/organizations/"+orgID+"/classes", map[string]string{"name": "Cohort A"}, 200)["id"].(float64)))
	classPath := "/api/v1/classes/" + classID
	code2 := teacher.call("GET", classPath, nil, 200)["joinCode"].(string)
	amina.call("POST", "/api/v1/join", map[string]string{"code": code2}, 200)
	amina.call("POST", "/api/v1/join", map[string]string{"code": "NOPE"}, 400)
	outsider.call("POST", "/api/v1/organizations", map[string]string{"name": "Other School"}, 200)
	for _, p := range []string{classPath, "/api/v1/submissions/1"} {
		outsider.call("GET", p, nil, 404)
	}
	outsider.call("POST", "/api/v1/organizations/"+orgID+"/classes", map[string]string{"name": "x"}, 404)
	work := map[string]any{"title": "Week 1", "dueAt": time.Now().Add(48 * time.Hour), "challenges": []string{"sum-two-numbers"}}
	outsider.call("POST", classPath+"/assignments", work, 404)
	amina.call("POST", classPath+"/assignments", work, 403)
	if v := amina.call("GET", classPath, nil, 200); v["joinCode"] != nil || v["students"] != nil || v["submissions"] != nil {
		t.Fatal("student sees staff data")
	}
	// Work done before the assignment stays private.
	if n := len(teacher.call("GET", classPath, nil, 200)["submissions"].([]any)); n != 0 {
		t.Fatal("earlier submissions visible: ", n)
	}
	teacher.call("GET", "/api/v1/submissions/1", nil, 404)
	teacher.call("POST", classPath+"/assignments", work, 200)
	_, res = wait(amina, amina.call("POST", "/api/v1/challenges/sum-two-numbers/submit", code("python", seeds[0].Solutions["python"]), 200))
	subs := teacher.call("GET", classPath, nil, 200)["submissions"].([]any)
	if len(subs) != 1 {
		t.Fatal("assigned submission missing: ", subs)
	}
	subPath := "/api/v1/submissions/" + strconv.Itoa(int(subs[0].(map[string]any)["id"].(float64)))
	outsider.call("GET", subPath, nil, 404)
	amina.call("POST", subPath+"/feedback", map[string]string{"comment": "me"}, 403)
	teacher.call("POST", subPath+"/feedback", map[string]string{"comment": "Nice and short."}, 200)
	if len(amina.call("GET", subPath, nil, 200)["feedback"].([]any)) != 1 {
		t.Fatal("feedback missing")
	}
	notes, _ := json.Marshal(amina.call("GET", "/api/v1/notifications", nil, 200))
	for _, want := range []string{"New assignment", "New feedback", "Achievement unlocked", "Certificate earned"} {
		if !strings.Contains(string(notes), want) {
			t.Fatal("notification missing: ", want)
		}
	}
	cert := amina.call("GET", "/api/v1/certificates", nil, 200)["list"].([]any)[0].(map[string]any)["number"].(string)
	if v := newClient().call("GET", "/api/v1/certificates/"+cert, nil, 200); v["name"] != "Amina" || v["email"] != nil {
		t.Fatal("verification: ", v)
	}
	newClient().call("GET", "/api/v1/certificates/GF-FAKE", nil, 404)
	head.call("POST", "/api/v1/account/delete", map[string]string{"current": "correct-horse-battery"}, 400)

	// Competitions: admin only, nothing visible early, ranking from server data.
	a.Redis.Do(ctx, "FLUSHDB")
	if _, err := a.DB.Exec("UPDATE users SET role='admin' WHERE email='head@example.com'"); err != nil {
		t.Fatal(err)
	}
	secret := map[string]any{"slug": "double-it", "title": "Double It", "difficulty": "easy", "category": "Functions", "xp": 25, "checker": "lines",
		"statement": "Double n.", "inputSpec": "n", "outputSpec": "2n", "hints": []string{}, "releaseAt": time.Now().Add(time.Hour),
		"tests": []map[string]any{{"input": "2", "expected": "4", "hidden": false}, {"input": "21", "expected": "42", "hidden": true}}}
	amina.call("POST", "/api/v1/admin/challenges", secret, 403)
	head.call("POST", "/api/v1/admin/challenges", secret, 200)
	head.call("POST", "/api/v1/admin/challenges", secret, 400)
	amina.call("GET", "/api/v1/challenges/double-it", nil, 404)
	amina.call("POST", "/api/v1/challenges/double-it/submit", code("python", "print(int(input())*2)"), 404)
	teacher.call("POST", classPath+"/assignments", map[string]any{"title": "x", "dueAt": time.Now().Add(time.Hour), "challenges": []string{"double-it"}}, 400)
	contest := func(start time.Time) string {
		r := head.call("POST", "/api/v1/admin/competitions", map[string]any{"title": "Cup", "description": "", "startsAt": start,
			"endsAt": time.Now().Add(3 * time.Hour), "challenges": []string{"double-it"}}, 200)
		return "/api/v1/competitions/" + strconv.Itoa(int(r["id"].(float64)))
	}
	later := contest(time.Now().Add(time.Hour))
	if v := amina.call("GET", later, nil, 200); v["state"] != "upcoming" || len(v["challenges"].([]any)) != 0 {
		t.Fatal("challenges visible early: ", v)
	}
	live := contest(time.Now().Add(-10 * time.Minute))
	if _, err := a.DB.Exec("UPDATE challenges SET release_at=now() WHERE slug='double-it'"); err != nil {
		t.Fatal(err)
	}
	amina.call("POST", live+"/join", map[string]any{}, 200)
	teacher.call("POST", live+"/join", map[string]any{}, 200)
	// The discussion stays locked until the challenge is solved.
	amina.call("GET", "/api/v1/challenges/double-it/comments", nil, 403)
	wait(amina, amina.call("POST", "/api/v1/challenges/double-it/submit", code("python", "print(0)"), 200))
	wait(amina, amina.call("POST", "/api/v1/challenges/double-it/submit", code("python", "print(int(input())*2)"), 200))
	board2 := amina.call("GET", live, nil, 200)["standings"].([]any)
	leader := board2[0].(map[string]any)
	if len(board2) != 2 || leader["name"] != "Amina" || leader["score"].(float64) != 25 || leader["penalty"].(float64) < 20 {
		t.Fatal("standings: ", board2)
	}
	amina.call("POST", "/api/v1/challenges/double-it/comments", map[string]string{"body": "Multiply by two."}, 200)
	teacher.call("GET", "/api/v1/challenges/double-it/comments", nil, 403)
	teacher.call("POST", "/api/v1/comments/1/report", map[string]any{}, 404)
	head.call("POST", "/api/v1/comments/1/report", map[string]any{}, 200)
	amina.call("GET", "/api/v1/admin/overview", nil, 403)
	if v := head.call("GET", "/api/v1/admin/overview", nil, 200); len(v["reports"].([]any)) != 1 {
		t.Fatal("overview: ", v)
	}
	head.call("POST", "/api/v1/admin/comments/1/hide", map[string]any{}, 200)
	if n := len(amina.call("GET", "/api/v1/challenges/double-it/comments", nil, 200)["list"].([]any)); n != 0 {
		t.Fatal("hidden comment shown")
	}

	// Projects: saved, versioned, exported, private to their owner.
	proj := map[string]any{"name": "Calc", "language": "python", "files": []map[string]string{{"name": "main.py", "content": "from util import f\nprint(f())"}, {"name": "util.py", "content": "def f(): return 7"}}}
	pid := strconv.Itoa(int(amina.call("POST", "/api/v1/projects", proj, 200)["id"].(float64)))
	_, res = wait(amina, amina.call("POST", "/api/v1/code/run", map[string]any{"language": "python", "files": proj["files"]}, 200))
	if res["stdout"] != "7\n" {
		t.Fatal("multi-file project: ", res)
	}
	proj["files"].([]map[string]string)[1]["content"] = "def f(): return 8"
	amina.call("POST", "/api/v1/projects/"+pid, proj, 200)
	if v := amina.call("GET", "/api/v1/projects/"+pid+"/versions", nil, 200)["list"].([]any); len(v) != 1 {
		t.Fatal("versions: ", v)
	}
	for _, p := range []string{"", "/versions/1", "/duplicate", "/delete"} {
		method, want := "GET", 404
		if p == "/duplicate" || p == "/delete" {
			method = "POST"
		}
		if p == "/delete" {
			want = 200 // a no-op for a non-owner
		}
		other.call(method, "/api/v1/projects/"+pid+p, map[string]any{}, want)
	}
	amina.call("GET", "/api/v1/projects/"+pid, nil, 200)
	zres, err := amina.http.Get(srv.URL + "/api/v1/projects/" + pid + "/export")
	if err != nil || zres.StatusCode != 200 || zres.Header.Get("Content-Type") != "application/zip" {
		t.Fatal("export failed")
	}
	zres.Body.Close()

	// Password reset signs out every session, and tokens are single use.
	brian := map[string]string{"email": "brian@example.com"}
	_, reset, _ := strings.Cut(newClient().call("POST", "/api/v1/auth/forgot-password", brian, 200)["devLink"].(string), "token=")
	newClient().call("POST", "/api/v1/auth/verify", map[string]string{"token": reset}, 400)
	newPass := map[string]string{"token": reset, "password": "another-long-password"}
	newClient().call("POST", "/api/v1/auth/reset-password", newPass, 200)
	newClient().call("POST", "/api/v1/auth/reset-password", newPass, 400)
	other.call("GET", "/api/v1/auth/me", nil, 401)
	other.call("POST", "/api/v1/auth/login", map[string]string{"email": "brian@example.com", "password": "another-long-password"}, 200)
	other.call("POST", "/api/v1/account/delete", map[string]string{"current": "wrong-password"}, 403)
	if len(other.call("GET", "/api/v1/account/export", nil, 200)) < 5 {
		t.Fatal("export is empty")
	}
	other.call("POST", "/api/v1/account/delete", map[string]string{"current": "another-long-password"}, 200)
	other.call("GET", "/api/v1/auth/me", nil, 401)
	other = signUp("chao@example.com")

	// Formatting with the real gofmt.
	_, res = wait(other, other.call("POST", "/api/v1/code/format", code("go", "package main\nfunc main( ){ }"), 200))
	if !strings.Contains(res["formatted"].(string), "func main() {}") {
		t.Fatalf("format: %v", res)
	}
}
