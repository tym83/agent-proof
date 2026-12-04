package golang

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// CoverProfile is a parsed `go test -coverprofile` file.
type CoverProfile struct {
	// blocks maps "importpath/file.go" to its blocks.
	blocks map[string][]coverBlock
}

type coverBlock struct {
	start, end int
	count      int
}

// ReadCoverProfile parses a coverage profile. Lines that do not have the
// block format are skipped, so merged profiles with repeated mode lines work.
func ReadCoverProfile(r io.Reader) (*CoverProfile, error) {
	p := &CoverProfile{blocks: map[string][]coverBlock{}}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "mode:") || line == "" {
			continue
		}
		// file.go:12.34,15.2 3 1
		file, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) != 3 {
			continue
		}
		span := strings.Split(fields[0], ",")
		if len(span) != 2 {
			continue
		}
		start, err1 := strconv.Atoi(strings.Split(span[0], ".")[0])
		end, err2 := strconv.Atoi(strings.Split(span[1], ".")[0])
		count, err3 := strconv.Atoi(fields[2])
		if err1 != nil || err2 != nil || err3 != nil {
			continue
		}
		p.blocks[file] = append(p.blocks[file], coverBlock{start: start, end: end, count: count})
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read coverage profile: %w", err)
	}
	return p, nil
}

// Line reports whether a line of a file (named by import path and file name)
// is instrumented and whether any test executed it.
func (p *CoverProfile) Line(file string, line int) (instrumented, covered bool) {
	for _, b := range p.blocks[file] {
		if line >= b.start && line <= b.end {
			instrumented = true
			if b.count > 0 {
				return true, true
			}
		}
	}
	return instrumented, false
}
