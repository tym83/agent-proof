package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime/debug"
	"strings"

	agentproof "github.com/tym83/agent-proof"
	"github.com/tym83/agent-proof/internal/engine"
)

// Exit codes.
const (
	exitClean    = 0
	exitFindings = 1
	exitUsage    = 2
	exitInfra    = 3
)

type env struct {
	stdout, stderr io.Writer
	getenv         func(string) string
}

// usageError is a wrong call; it exits 2.
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usagef(format string, args ...any) error { return usageError{msg: fmt.Sprintf(format, args...)} }

// command is one CLI command. name may have two words ("report push").
type command struct {
	name    string
	args    string
	summary string
	long    string
	flags   func(fs *flag.FlagSet, o *options)
	run     func(ctx context.Context, e env, o *options, args []string) (int, error)
}

func run(ctx context.Context, args []string, e env) int {
	if len(args) == 0 {
		fmt.Fprint(e.stderr, topUsage())
		return exitUsage
	}
	switch args[0] {
	case "-h", "--help", "help":
		fmt.Fprint(e.stdout, topUsage())
		return exitClean
	}
	cmd, rest := lookup(args)
	if cmd == nil {
		fmt.Fprintf(e.stderr, "agent-proof: unknown command %q\nRun 'agent-proof --help' for the list of commands.\n", strings.Join(args[:min(2, len(args))], " "))
		return exitUsage
	}
	o := &options{}
	fs := flag.NewFlagSet(cmd.name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if cmd.flags != nil {
		cmd.flags(fs, o)
	}
	if err := fs.Parse(rest); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(e.stdout, commandHelp(cmd, fs))
			return exitClean
		}
		fmt.Fprintf(e.stderr, "agent-proof %s: %v\nRun 'agent-proof %s --help' for usage.\n", cmd.name, err, cmd.name)
		return exitUsage
	}
	code, err := cmd.run(ctx, e, o, fs.Args())
	if err == nil {
		return code
	}
	var ue usageError
	var eu *engine.UsageError
	if errors.As(err, &ue) || errors.As(err, &eu) {
		fmt.Fprintf(e.stderr, "agent-proof %s: %v\nRun 'agent-proof %s --help' for usage.\n", cmd.name, err, cmd.name)
		return exitUsage
	}
	fmt.Fprintf(e.stderr, "agent-proof %s: %v\n", cmd.name, err)
	if o.output == "github" {
		fmt.Fprintf(e.stdout, "::error title=agent-proof infrastructure::%s\n", strings.ReplaceAll(err.Error(), "\n", "%0A"))
	}
	return exitInfra
}

func lookup(args []string) (*command, []string) {
	cmds := commands()
	if len(args) >= 2 {
		for i := range cmds {
			if cmds[i].name == args[0]+" "+args[1] {
				return &cmds[i], args[2:]
			}
		}
	}
	for i := range cmds {
		if cmds[i].name == args[0] {
			return &cmds[i], args[1:]
		}
	}
	return nil, nil
}

func topUsage() string {
	var b strings.Builder
	b.WriteString("agent-proof decides from the base branch's policy whether a pull request may be merged.\n\n")
	b.WriteString("Usage: agent-proof <command> [flags]\n\nCommands:\n")
	for _, c := range commands() {
		fmt.Fprintf(&b, "  %-18s %s\n", c.name, c.summary)
	}
	b.WriteString("\nExit codes: 0 clean, 1 findings, 2 usage error, 3 infrastructure error.\n")
	b.WriteString("Run 'agent-proof <command> --help' for the flags of a command.\n")
	return b.String()
}

func commandHelp(c *command, fs *flag.FlagSet) string {
	var b strings.Builder
	usage := "agent-proof " + c.name
	hasFlags := false
	fs.VisitAll(func(*flag.Flag) { hasFlags = true })
	if hasFlags {
		usage += " [flags]"
	}
	if c.args != "" {
		usage += " " + c.args
	}
	fmt.Fprintf(&b, "Usage: %s\n\n%s\n", usage, c.summary)
	if c.long != "" {
		fmt.Fprintf(&b, "\n%s\n", strings.TrimSpace(c.long))
	}
	if hasFlags {
		b.WriteString("\nFlags:\n")
		fs.VisitAll(func(f *flag.Flag) {
			typ, usage := flag.UnquoteUsage(f)
			dash := "--"
			if len(f.Name) == 1 {
				dash = "-"
			}
			line := "  " + dash + f.Name
			if typ != "" {
				line += " " + typ
			}
			fmt.Fprintf(&b, "%s\n        %s", line, usage)
			if f.DefValue != "" && f.DefValue != "false" && f.DefValue != "0" {
				fmt.Fprintf(&b, " (default %q)", f.DefValue)
			}
			b.WriteString("\n")
		})
	}
	return b.String()
}

// buildVersion returns the version and commit of this binary.
func buildVersion() (string, string) {
	v, c := version, commit
	if v == "" {
		v = agentproof.Version()
	}
	if c == "" {
		if info, ok := debug.ReadBuildInfo(); ok {
			for _, s := range info.Settings {
				if s.Key == "vcs.revision" {
					c = s.Value
				}
			}
		}
	}
	return v, c
}
