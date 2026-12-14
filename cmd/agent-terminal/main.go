// Command agent-terminal drives terminal programs headlessly and takes
// screenshots that an AI agent can read.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/lendradev/agent-terminal/internal/cli"
)

const usage = `agent-terminal - headless driver and screenshot tool for terminal apps

Usage:
  agent-terminal run [flags] <command> [args...]   run a program and take one snapshot
  agent-terminal script [flags] <script.json>        run a JSON script of steps
  agent-terminal serve [flags] [command] [args...]   serve sessions over HTTP

Flags:
  --cols N        terminal width in cells (default 80)
  --rows N        terminal height in cells (default 24)
  --font PATH     monospace font file (default: auto detect a system font)
  --size N        font size in pixels (default 16)
  --out PATH      PNG output path (default snapshot.png)
  --json PATH     write the screen grid as JSON
  --text PATH     write the screen as plain text
  --wait DUR      wait for the program to be quiet (default 800ms)
  --dir PATH      working directory of the program
  --env K=V       environment variable for the program (repeatable)
  --addr ADDR     listen address for serve (default 127.0.0.1:8733)
  --quiet         do not print progress messages
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// atoi parses a decimal integer, falling back when the value is not a number.
func atoi(raw string, fallback int) int {
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Print(usage)
		return nil
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	case "run":
		return runRun(args[1:])
	case "script":
		return runScript(args[1:])
	case "serve":
		return runServe(args[1:])
	default:
		fmt.Print(usage)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runRun(args []string) error {
	opts, rest, err := parseFlags(args)
	if err != nil {
		return err
	}
	if len(rest) == 0 {
		return fmt.Errorf("run needs a command")
	}
	return cli.RunOnce(rest[0], rest[1:], opts)
}

func runScript(args []string) error {
	opts, rest, err := parseFlags(args)
	if err != nil {
		return err
	}
	if len(rest) == 0 {
		return fmt.Errorf("script needs a path to a JSON script")
	}
	return cli.RunScript(rest[0], opts)
}

func runServe(args []string) error {
	opts, rest, err := parseFlags(args)
	if err != nil {
		return err
	}
	command := ""
	programArgs := []string{}
	if len(rest) > 0 {
		command, programArgs = rest[0], rest[1:]
	}
	addr := opts.Addr
	if addr == "" {
		addr = "127.0.0.1:8733"
	}
	return cli.Serve(command, programArgs, opts, addr)
}

// parseFlags reads the shared flags and returns the remaining arguments.
func parseFlags(args []string) (cli.Options, []string, error) {
	opts := cli.Options{Cols: 80, Rows: 24, Size: 16, Addr: "127.0.0.1:8733"}
	rest := []string{}
	program := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if program {
			rest = append(rest, arg)
			continue
		}
		next := func() (string, error) {
			if i+1 >= len(args) {
				return "", fmt.Errorf("flag %s needs a value", arg)
			}
			i++
			return args[i], nil
		}
		var err error
		switch {
		case arg == "--cols":
			var v string
			if v, err = next(); err == nil {
				opts.Cols = atoi(v, opts.Cols)
			}
		case arg == "--rows":
			var v string
			if v, err = next(); err == nil {
				opts.Rows = atoi(v, opts.Rows)
			}
		case arg == "--font":
			opts.Font, err = next()
		case arg == "--size":
			var v string
			if v, err = next(); err == nil {
				opts.Size = atoi(v, opts.Size)
			}
		case arg == "--out":
			opts.Out, err = next()
		case arg == "--json":
			opts.JSON, err = next()
		case arg == "--text":
			opts.Text, err = next()
		case arg == "--wait":
			opts.Wait, err = next()
		case arg == "--dir":
			opts.Dir, err = next()
		case arg == "--env":
			var v string
			if v, err = next(); err == nil {
				opts.Env = append(opts.Env, v)
			}
		case arg == "--addr":
			opts.Addr, err = next()
		case arg == "--quiet":
			opts.Quiet = true
		case arg == "--":
			program = true
		case strings.HasPrefix(arg, "-"):
			return opts, nil, fmt.Errorf("unknown flag %q", arg)
		default:
			rest = append(rest, arg)
		}
		if err != nil {
			return opts, nil, err
		}
	}
	return opts, rest, nil
}
