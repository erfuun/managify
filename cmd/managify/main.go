// Command managify is a terminal UI for a handful of your own Linux servers.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/erfuun/managify/internal/appdir"
	"github.com/erfuun/managify/internal/cli"
	"github.com/erfuun/managify/internal/inventory"
	"github.com/erfuun/managify/internal/secrets"
	"github.com/erfuun/managify/internal/snippets"
	"github.com/erfuun/managify/internal/sshx"
	"github.com/erfuun/managify/internal/tui"
)

func main() {
	code, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "managify:", err)
		os.Exit(1)
	}
	os.Exit(code)
}

// run opens the terminal UI, or with arguments runs one command and exits.
func run(args []string) (int, error) {
	configDir, err := appdir.ConfigDir()
	if err != nil {
		return 0, err
	}
	dataDir, err := appdir.DataDir()
	if err != nil {
		return 0, err
	}
	for _, d := range []string{configDir, dataDir} {
		if err := appdir.EnsureDir(d); err != nil {
			return 0, err
		}
	}
	// A file that does not parse is reported and left alone, never overwritten.
	inv, err := inventory.Load(filepath.Join(configDir, "servers.yaml"))
	if err != nil {
		return 0, err
	}
	snips, err := snippets.Load(filepath.Join(configDir, "snippets.yaml"))
	if err != nil {
		return 0, err
	}
	knownHosts, err := appdir.KnownHostsPath()
	if err != nil {
		return 0, err
	}
	store, session := secrets.NewKeyring(), secrets.NewSession()
	prompts := sshx.NewQueue()
	refuser := &cli.Refuser{}
	creds := &sshx.Creds{Store: store, Session: session, Prompter: prompts}
	if len(args) > 0 {
		creds.Prompter = refuser // nobody is there to answer
	}
	dialer := &sshx.Dialer{KnownHosts: knownHosts, Creds: creds, Lookup: inv.Get}
	pool := sshx.NewPool(dialer)
	dialer.Jump = pool.Get
	defer pool.Close()

	if len(args) > 0 {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		return cli.Main(ctx, cli.Deps{
			Inv: inv, Pool: pool, Creds: creds, Refuser: refuser,
			DataDir: dataDir, Now: time.Now, JumpName: inv.JumpName,
			Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr,
		}, args), nil
	}

	deps := tui.Deps{
		Inv:      inv,
		Secrets:  store,
		Session:  session,
		DataDir:  dataDir,
		Now:      time.Now,
		Snippets: snips,
		Pool:     pool,
		Creds:    creds,
		Prompts:  prompts,
	}
	_, err = tea.NewProgram(tui.New(deps), tea.WithAltScreen()).Run()
	return 0, err
}
