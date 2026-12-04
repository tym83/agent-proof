package report

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// PRBody reads and writes the body of the current branch's pull request.
type PRBody interface {
	Body(ctx context.Context) (string, error)
	SetBody(ctx context.Context, body string) error
}

// GHCLI is a PRBody backed by the gh command in a working tree.
type GHCLI struct {
	Dir string
}

// Body returns the pull request body.
func (g GHCLI) Body(ctx context.Context) (string, error) {
	out, err := g.run(ctx, nil, "pr", "view", "--json", "body", "--jq", ".body")
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(out, "\n"), nil
}

// SetBody replaces the pull request body.
func (g GHCLI) SetBody(ctx context.Context, body string) error {
	_, err := g.run(ctx, []byte(body), "pr", "edit", "--body-file", "-")
	return err
}

func (g GHCLI) run(ctx context.Context, stdin []byte, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Dir = g.Dir
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("gh %s: %w: %s", strings.Join(args[:2], " "), err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

// Push validates the local report and writes its block into the pull
// request body, keeping the rest of the body.
func Push(ctx context.Context, local Local, pr PRBody) error {
	text, ok, err := local.ReadReport()
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("no local report at %s; run agent-proof task start <brief>", local.ReportPath())
	}
	if _, err := Parse(text); err != nil {
		return fmt.Errorf("local report %s: %w", local.ReportPath(), err)
	}
	block, err := Block(text)
	if err != nil {
		return fmt.Errorf("local report %s: %w", local.ReportPath(), err)
	}
	body, err := pr.Body(ctx)
	if err != nil {
		return fmt.Errorf("read pull request body: %w", err)
	}
	if err := pr.SetBody(ctx, Replace(body, block)); err != nil {
		return fmt.Errorf("update pull request body: %w", err)
	}
	return nil
}
