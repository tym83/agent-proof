// Package approval reads pull requests, reviews and branch rules through the
// GitHub REST API with a read-only token, and turns approver reviews into
// decisions: which finding IDs are approved for the head commit and how
// disputes were resolved.
package approval

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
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

// GitHub is the read-only part of the GitHub API the verdict uses. Tests use
// a fake; Client talks to the real API.
type GitHub interface {
	PullRequest(ctx context.Context, repo string, number int) (PullRequest, error)
	Reviews(ctx context.Context, repo string, number int) ([]Review, error)
	BranchRules(ctx context.Context, repo, branch string) ([]Rule, error)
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
		return "", fmt.Errorf("GitHub API %s: %s: %.200s", path, resp.Status, body)
	}
	if err := json.Unmarshal(body, v); err != nil {
		return "", fmt.Errorf("GitHub API %s: decode: %w", path, err)
	}
	return resp.Header.Get("Link"), nil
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
