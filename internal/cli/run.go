package cli

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lendradev/agent-terminal/internal/render"
	"github.com/lendradev/agent-terminal/internal/term"
)

// RunOnce starts a program, waits for it to settle and writes one snapshot.
func RunOnce(command string, args []string, opts Options) error {
	font, err := render.LoadFont(opts.Font, opts.Size)
	if err != nil {
		return err
	}
	defer font.Close()
	session, err := term.New(term.Config{
		Command: command,
		Args:    args,
		Cols:    opts.Cols,
		Rows:    opts.Rows,
		Dir:     opts.Dir,
		Env:     opts.Env,
	})
	if err != nil {
		return err
	}
	defer session.Close()
	session.WaitIdle(parseDuration(opts.Wait, "800ms"), 15*time.Second)
	if opts.Text != "" {
		grid := session.Snapshot()
		if err := writeFile(opts.Text, []byte(grid.Text)); err != nil {
			return fmt.Errorf("write %q: %w", opts.Text, err)
		}
	}
	if opts.JSON != "" {
		data, err := session.SnapshotJSON()
		if err != nil {
			return err
		}
		if err := writeFile(opts.JSON, data); err != nil {
			return fmt.Errorf("write %q: %w", opts.JSON, err)
		}
	}
	out := opts.Out
	if out == "" {
		out = "snapshot.png"
	}
	return writeSnapshot(session, font, out, opts)
}

// Serve exposes terminal sessions over a local HTTP API for an agent to
// drive. The command given on the command line starts as the first session;
// further sessions are created with POST /sessions.
func Serve(command string, args []string, opts Options, addr string) error {
	font, err := render.LoadFont(opts.Font, opts.Size)
	if err != nil {
		return err
	}
	defer font.Close()
	manager := NewManager(font, opts)
	defer manager.CloseAll()
	if command != "" {
		if _, err := manager.Create(SessionSpec{Command: command, Args: args}); err != nil {
			return err
		}
	}
	srv := newServer(manager, font, opts)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		_ = srv.Close()
	}()
	fmt.Printf("listening on %s\n", addr)
	return srv.ListenAndServe(addr)
}
