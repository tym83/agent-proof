package diff

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
)

// Tree is the file list of one revision with a reader for file contents.
// A Tree is safe for concurrent use.
type Tree struct {
	rev   string
	paths []string
	cat   *catFile
}

// Rev returns the revision the tree was read from.
func (t *Tree) Rev() string { return t.rev }

// Paths returns every file path in the tree, sorted by git.
func (t *Tree) Paths() []string { return t.paths }

// Read returns the contents of path. The boolean is false when the file does
// not exist at this revision.
func (t *Tree) Read(path string) ([]byte, bool, error) {
	return t.cat.read(t.rev + ":" + path)
}

// Close stops the git process that serves file contents.
func (t *Tree) Close() error { return t.cat.close() }

// catFile keeps one `git cat-file --batch` process, so reading hundreds of
// files does not start hundreds of processes.
type catFile struct {
	mu    sync.Mutex
	cmd   *exec.Cmd
	stdin io.WriteCloser
	out   *bufio.Reader
}

func (r *Repo) startCatFile(ctx context.Context) (*catFile, error) {
	cmd := r.command(ctx, nil, "cat-file", "--batch")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("start git cat-file: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("start git cat-file: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start git cat-file: %w", err)
	}
	return &catFile{cmd: cmd, stdin: stdin, out: bufio.NewReader(stdout)}, nil
}

func (c *catFile) read(object string) ([]byte, bool, error) {
	if strings.ContainsAny(object, "\n") {
		return nil, false, fmt.Errorf("read %q: path contains a newline", object)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, err := io.WriteString(c.stdin, object+"\n"); err != nil {
		return nil, false, fmt.Errorf("read %s: %w", object, err)
	}
	header, err := c.out.ReadString('\n')
	if err != nil {
		return nil, false, fmt.Errorf("read %s: %w", object, err)
	}
	if strings.HasSuffix(header, " missing\n") {
		return nil, false, nil
	}
	fields := strings.Fields(header)
	if len(fields) != 3 {
		return nil, false, fmt.Errorf("read %s: unexpected cat-file header %q", object, header)
	}
	size, err := strconv.Atoi(fields[2])
	if err != nil {
		return nil, false, fmt.Errorf("read %s: bad size in header %q: %w", object, header, err)
	}
	data := make([]byte, size+1) // contents and the trailing newline
	if _, err := io.ReadFull(c.out, data); err != nil {
		return nil, false, fmt.Errorf("read %s: %w", object, err)
	}
	if fields[1] != "blob" {
		return nil, false, nil
	}
	return data[:size], true, nil
}

func (c *catFile) close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cmd == nil {
		return nil
	}
	_ = c.stdin.Close()
	err := c.cmd.Wait()
	c.cmd = nil
	if err != nil {
		return fmt.Errorf("stop git cat-file: %w", err)
	}
	return nil
}
