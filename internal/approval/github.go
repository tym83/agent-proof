// Package approval reads pull requests, reviews and branch rules through the
// GitHub REST API with a read-only token, and turns approver reviews into
// decisions: which finding IDs are approved for the head commit and how
// disputes were resolved.
package approval

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// PullRequest is what the verdict needs from a pull request.
type PullRequest struct {
	Number  int
	Title   string
	Body    string
	HeadSHA string
	BaseRef string
}

// Review is one pull request review.
type Review struct {
	UserID   int64
	Login    string
	State    string
	Body     string
	CommitID string
}

// Rule is one active rule on a branch, from GET
// /repos/{owner}/{repo}/rules/branches/{branch}.
type Rule struct {
	Type       string          `json:"type"`
	Parameters json.RawMessage `json:"parameters"`
}

// Job is one GitHub Actions job, from GET /repos/{owner}/{repo}/actions/jobs/{id}.
type Job struct {
	ID         int64
	RunID      int64
	HeadSHA    string
	Status     string
	Conclusion string
}

// GitHub is the read-only part of the GitHub API the verdict uses. Tests use
// a fake; Client talks to the real API.
type GitHub interface {
	PullRequest(ctx context.Context, repo string, number int) (PullRequest, error)
	Reviews(ctx context.Context, repo string, number int) ([]Review, error)
	BranchRules(ctx context.Context, repo, branch string) ([]Rule, error)
	// Job reads an Actions job; a job that does not exist returns an error
	// for which IsNotFound is true.
	Job(ctx context.Context, repo string, id int64) (Job, error)
}

// StatusError is a GitHub API response other than 200 OK.
type StatusError struct {
	Path   string
	Status string
	Code   int
	Body   string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("GitHub API %s: %s: %.200s", e.Path, e.Status, e.Body)
}

// IsNotFound reports whether err is a 404 from the GitHub API.
func IsNotFound(err error) bool {
	se, ok := errors.AsType[*StatusError](err)
	return ok && se.Code == http.StatusNotFound
}

// Client calls the GitHub REST API.
type Client struct {
	// BaseURL is https://api.github.com or a GitHub Enterprise API root.
	BaseURL string
	Token   string
	HTTP    *http.Client
}

var _ GitHub = (*Client)(nil)

// NewClient returns a client for baseURL with a token; an empty baseURL
// means https://api.github.com.
func NewClient(baseURL, token string) *Client {
	if baseURL == "" {
		baseURL = "https://api.github.com"
	}
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), Token: token, HTTP: &http.Client{Timeout: 30 * time.Second}}
}

// PullRequest reads a pull request. The body is read at run time, not from
// the workflow event, so an edited report is the one judged.
func (c *Client) PullRequest(ctx context.Context, repo string, number int) (PullRequest, error) {
	var pr struct {
		Number int    `json:"number"`
		Title  string `json:"title"`
		Body   string `json:"body"`
		Head   struct {
			SHA string `json:"sha"`
		} `json:"head"`
		Base struct {
			Ref string `json:"ref"`
		} `json:"base"`
	}
	if _, err := c.get(ctx, fmt.Sprintf("/repos/%s/pulls/%d", repo, number), &pr); err != nil {
		return PullRequest{}, err
	}
	return PullRequest{Number: pr.Number, Title: pr.Title, Body: pr.Body, HeadSHA: pr.Head.SHA, BaseRef: pr.Base.Ref}, nil
}

// Reviews reads every review of a pull request, following pagination.
func (c *Client) Reviews(ctx context.Context, repo string, number int) ([]Review, error) {
	var out []Review
	next := fmt.Sprintf("/repos/%s/pulls/%d/reviews?per_page=100", repo, number)
	for next != "" {
		var page []struct {
			User struct {
				ID    int64  `json:"id"`
				Login string `json:"login"`
			} `json:"user"`
			State    string `json:"state"`
			Body     string `json:"body"`
			CommitID string `json:"commit_id"`
		}
		link, err := c.get(ctx, next, &page)
		if err != nil {
			return nil, err
		}
		for _, r := range page {
			out = append(out, Review{UserID: r.User.ID, Login: r.User.Login, State: r.State, Body: r.Body, CommitID: r.CommitID})
		}
		next = nextPage(link)
	}
	return out, nil
}

// BranchRules reads the rules that apply to a branch.
func (c *Client) BranchRules(ctx context.Context, repo, branch string) ([]Rule, error) {
	var rules []Rule
	if _, err := c.get(ctx, fmt.Sprintf("/repos/%s/rules/branches/%s?per_page=100", repo, url.PathEscape(branch)), &rules); err != nil {
		return nil, err
	}
	return rules, nil
}

// Job reads one Actions job of a repository.
func (c *Client) Job(ctx context.Context, repo string, id int64) (Job, error) {
	var j struct {
		ID         int64  `json:"id"`
		RunID      int64  `json:"run_id"`
		HeadSHA    string `json:"head_sha"`
		Status     string `json:"status"`
		Conclusion string `json:"conclusion"`
	}
	if _, err := c.get(ctx, fmt.Sprintf("/repos/%s/actions/jobs/%d", repo, id), &j); err != nil {
		return Job{}, err
	}
	return Job{ID: j.ID, RunID: j.RunID, HeadSHA: j.HeadSHA, Status: j.Status, Conclusion: j.Conclusion}, nil
}

// WebHost returns the host of the GitHub web pages that belong to the API
// root: github.com for api.github.com, the same host for GitHub Enterprise
// Server, whose API lives under /api/v3.
func (c *Client) WebHost() string {
	u, err := url.Parse(c.BaseURL)
	if err != nil {
		return ""
	}
	if u.Host == "api.github.com" {
		return "github.com"
	}
	return u.Host
}

// get fetches path (or an absolute URL from a Link header) into v and returns
// the Link header.
func (c *Client) get(ctx context.Context, path string, v any) (string, error) {
	target := path
	if strings.HasPrefix(path, "/") {
		target = c.BaseURL + path
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return "", fmt.Errorf("GitHub API %s: %w", path, err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "agent-proof")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("GitHub API %s: %w", path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return "", fmt.Errorf("GitHub API %s: read body: %w", path, err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", &StatusError{Path: path, Status: resp.Status, Code: resp.StatusCode, Body: string(body)}
	}
	if err := json.Unmarshal(body, v); err != nil {
		return "", fmt.Errorf("GitHub API %s: decode: %w", path, err)
	}
	return resp.Header.Get("Link"), nil
}

// JobRef is a job named by its web URL,
// https://<host>/<owner>/<repo>/actions/runs/<run>/job/<job>.
type JobRef struct {
	Host  string
	Repo  string
	RunID int64
	JobID int64
}

// ParseJobURL reads a job URL as GitHub shows it on the checks page and in
// the job's html_url.
func ParseJobURL(raw string) (JobRef, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return JobRef{}, fmt.Errorf("%q is not an https URL", raw)
	}
	seg := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(seg) != 7 || seg[2] != "actions" || seg[3] != "runs" || (seg[5] != "job" && seg[5] != "jobs") {
		return JobRef{}, fmt.Errorf("%q is not the URL of a job: want https://<host>/<owner>/<repo>/actions/runs/<run ID>/job/<job ID>", raw)
	}
	run, err1 := strconv.ParseInt(seg[4], 10, 64)
	job, err2 := strconv.ParseInt(seg[6], 10, 64)
	if err1 != nil || err2 != nil || run < 1 || job < 1 {
		return JobRef{}, fmt.Errorf("%q has no numeric run and job IDs", raw)
	}
	return JobRef{Host: u.Host, Repo: seg[0] + "/" + seg[1], RunID: run, JobID: job}, nil
}

// nextPage returns the rel="next" URL of a Link header.
func nextPage(link string) string {
	for part := range strings.SplitSeq(link, ",") {
		seg := strings.Split(part, ";")
		if len(seg) < 2 || !strings.Contains(seg[1], `rel="next"`) {
			continue
		}
		return strings.Trim(strings.TrimSpace(seg[0]), "<>")
	}
	return ""
}
