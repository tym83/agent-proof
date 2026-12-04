package approval_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/tym83/agent-proof/internal/approval"
)

func TestDecisions(t *testing.T) {
	t.Parallel()
	head := "h"
	reviews := []approval.Review{
		{UserID: 1, Login: "owner", State: "APPROVED", CommitID: head, Body: "Looks fine.\nagent-proof approve 0123456789ab, aaaaaaaaaaaa\nagent-proof approve notanid"},
		{UserID: 1, Login: "owner", State: "APPROVED", CommitID: "old", Body: "agent-proof approve bbbbbbbbbbbb"},
		{UserID: 2, Login: "agent", State: "APPROVED", CommitID: head, Body: "agent-proof approve cccccccccccc"},
		{UserID: 1, Login: "owner", State: "DISMISSED", CommitID: head, Body: "agent-proof approve dddddddddddd"},
		{UserID: 1, Login: "owner", State: "COMMENTED", CommitID: "old", Body: "agent-proof dispute TestA accept\nagent-proof dispute TestB accept"},
		{UserID: 1, Login: "owner", State: "COMMENTED", CommitID: head, Body: "agent-proof dispute TestB reject"},
	}
	d := approval.Decisions(reviews, []int64{1}, head)
	var ids []string
	for id := range d.Approved {
		ids = append(ids, id)
	}
	if d := cmp.Diff([]string{"0123456789ab", "aaaaaaaaaaaa"}, sorted(ids)); d != "" {
		t.Errorf("approved IDs (-want +got):\n%s", d)
	}
	if !d.Disputes["TestA"].Accept || d.Disputes["TestB"].Accept {
		t.Errorf("disputes: %+v (the latest decision must win)", d.Disputes)
	}
}

func sorted(s []string) []string {
	for i := range s {
		for j := i + 1; j < len(s); j++ {
			if s[j] < s[i] {
				s[i], s[j] = s[j], s[i]
			}
		}
	}
	return s
}

func TestClient(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("GET /repos/o/r/pulls/7", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		fmt.Fprint(w, `{"number":7,"title":"fix: x","body":"b","head":{"sha":"h"},"base":{"ref":"main"}}`)
	})
	mux.HandleFunc("GET /repos/o/r/pulls/7/reviews", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			fmt.Fprint(w, `[{"user":{"id":2,"login":"b"},"state":"COMMENTED","body":"y","commit_id":"h"}]`)
			return
		}
		w.Header().Set("Link", fmt.Sprintf(`<%s/repos/o/r/pulls/7/reviews?per_page=100&page=2>; rel="next"`, srv.URL))
		fmt.Fprint(w, `[{"user":{"id":1,"login":"a"},"state":"APPROVED","body":"x","commit_id":"h"}]`)
	})
	mux.HandleFunc("GET /repos/o/r/rules/branches/main", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `[{"type":"non_fast_forward"}]`)
	})
	mux.HandleFunc("GET /repos/o/r/actions/jobs/11", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"id":11,"run_id":5,"head_sha":"h","status":"completed","conclusion":"success"}`)
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()

	c := approval.NewClient(srv.URL, "tok")
	pr, err := c.PullRequest(t.Context(), "o/r", 7)
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff(approval.PullRequest{Number: 7, Title: "fix: x", Body: "b", HeadSHA: "h", BaseRef: "main"}, pr); d != "" {
		t.Errorf("pull request (-want +got):\n%s", d)
	}
	reviews, err := c.Reviews(t.Context(), "o/r", 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(reviews) != 2 || reviews[1].UserID != 2 || reviews[0].CommitID != "h" {
		t.Errorf("reviews over two pages: %+v", reviews)
	}
	rules, err := c.BranchRules(t.Context(), "o/r", "main")
	if err != nil || len(rules) != 1 || rules[0].Type != "non_fast_forward" {
		t.Errorf("rules %+v, %v", rules, err)
	}
	job, err := c.Job(t.Context(), "o/r", 11)
	if d := cmp.Diff(approval.Job{ID: 11, RunID: 5, HeadSHA: "h", Status: "completed", Conclusion: "success"}, job); err != nil || d != "" {
		t.Errorf("job (-want +got):\n%s%v", d, err)
	}
	if _, err := c.Job(t.Context(), "o/r", 12); !approval.IsNotFound(err) {
		t.Errorf("a missing job: %v, want a not-found error", err)
	}
	if _, err := approval.NewClient(srv.URL, "wrong").PullRequest(t.Context(), "o/r", 7); err == nil || approval.IsNotFound(err) {
		t.Errorf("an HTTP 401: %v", err)
	}
}

func TestParseJobURL(t *testing.T) {
	t.Parallel()
	ref, err := approval.ParseJobURL("https://github.com/o/r/actions/runs/123/job/456")
	if d := cmp.Diff(approval.JobRef{Host: "github.com", Repo: "o/r", RunID: 123, JobID: 456}, ref); err != nil || d != "" {
		t.Errorf("job URL (-want +got):\n%s%v", d, err)
	}
	for _, bad := range []string{
		"none", "local", "http://github.com/o/r/actions/runs/1/job/2", "https://github.com/o/r/actions/runs/1",
		"https://github.com/o/r/pull/3", "https://github.com/o/r/actions/runs/x/job/2",
	} {
		if _, err := approval.ParseJobURL(bad); err == nil {
			t.Errorf("ParseJobURL(%q) accepted a URL that names no job", bad)
		}
	}
	if h := approval.NewClient("", "").WebHost(); h != "github.com" {
		t.Errorf("WebHost of api.github.com = %q", h)
	}
	if h := approval.NewClient("https://ghe.example/api/v3", "").WebHost(); h != "ghe.example" {
		t.Errorf("WebHost of an Enterprise Server = %q", h)
	}
}
