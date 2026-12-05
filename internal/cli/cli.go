// Package cli is Managify without the terminal UI: commands that run, print
// and exit, for scripts and for tools that drive Managify on someone's behalf.
// It never prompts. Anything that would need an answer (an unsaved password, a
// key passphrase, a new host key) fails with a hint instead.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"golang.org/x/term"

	"github.com/erfuun/managify/internal/friendly"
	"github.com/erfuun/managify/internal/inventory"
	"github.com/erfuun/managify/internal/job"
	"github.com/erfuun/managify/internal/remote"
	"github.com/erfuun/managify/internal/sshx"
)

// Exit codes besides a remote command's own.
const (
	ExitUsage  = 2   // bad arguments or an unknown server
	ExitFailed = 255 // could not run at all, as ssh does
)

type Deps struct {
	Inv      *inventory.Inventory
	Pool     *sshx.Pool
	Creds    *sshx.Creds // used for sudo; its Prompter must be Refuser
	Refuser  *Refuser
	DataDir  string
	Now      func() time.Time
	JumpName func(inventory.Server) string
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
}

// Refuser is the Prompter for runs with nobody to answer. It declines every
// prompt and remembers what was asked, so the failure can say what is missing.
type Refuser struct {
	mu    sync.Mutex
	asked []sshx.PromptRequest
}

func (r *Refuser) Ask(_ context.Context, req sshx.PromptRequest) (sshx.PromptReply, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.asked = append(r.asked, req)
	return sshx.PromptReply{}, sshx.ErrPromptCancelled
}

// askedFor is the first prompt declined while reaching s: for s itself or
// for its jump server.
func (r *Refuser) askedFor(s inventory.Server) (sshx.PromptRequest, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, q := range r.asked {
		if q.Server.ID == s.ID || (s.Jump != "" && q.Server.ID == s.Jump) {
			return q, true
		}
	}
	return sshx.PromptRequest{}, false
}

const usage = `Usage:
  managify                          open the terminal UI
  managify list                     list saved servers
  managify run [flags] SERVER[,SERVER...] [COMMAND...]
                                    run COMMAND, or the script on stdin, and print its output

Run flags:
  -sudo           run the command with sudo
  -timeout DUR    give up after DUR (default 30m), e.g. 90s or 2h

SERVER is a saved server's name (any case) or ID. With several servers the
command runs on all of them at once and each line is prefixed with the name.
With one server, its exit code is managify's; with several, managify exits 0
only if every run succeeded. 2 means bad arguments or an unknown server, 255
that a server could not be reached or the command could not start.

run never prompts: save passwords in the UI, load key passphrases into
ssh-agent, and connect once from the UI to trust a new host key.
Every run is logged under the outputs folder, as in the UI.
`

// Main runs args (without the program name) and returns the exit code.
func Main(ctx context.Context, d Deps, args []string) int {
	if len(args) == 0 {
		fmt.Fprint(d.Stderr, usage)
		return ExitUsage
	}
	switch args[0] {
	case "list":
		return list(d)
	case "run":
		return run(ctx, d, args[1:])
	case "help", "-h", "-help", "--help":
		fmt.Fprint(d.Stdout, usage)
		return 0
	}
	fmt.Fprintf(d.Stderr, "managify: unknown command %q\n\n%s", args[0], usage)
	return ExitUsage
}

func list(d Deps) int {
	w := tabwriter.NewWriter(d.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tADDRESS\tUSER\tAUTH\tVIA")
	for _, s := range d.Inv.Servers {
		via := d.Inv.JumpName(s)
		if via == "" {
			via = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", s.Name, s.Addr(), s.User, s.Auth, via)
	}
	w.Flush()
	return 0
}

func run(ctx context.Context, d Deps, args []string) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(d.Stderr)
	fs.Usage = func() { fmt.Fprint(d.Stderr, usage) }
	sudo := fs.Bool("sudo", false, "")
	timeout := fs.Duration("timeout", 30*time.Minute, "")
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}
	if fs.NArg() == 0 {
		fmt.Fprint(d.Stderr, "managify: run needs a server\n\n"+usage)
		return ExitUsage
	}
	servers, err := find(d.Inv, fs.Arg(0))
	if err != nil {
		fmt.Fprintln(d.Stderr, "managify:", err)
		return ExitUsage
	}
	cmd := strings.Join(fs.Args()[1:], " ")
	if cmd == "" && isTerminal(d.Stdin) {
		fmt.Fprintln(d.Stderr, "managify: give a command, or pipe a script on stdin")
		return ExitUsage
	}
	if cmd == "" {
		b, err := io.ReadAll(d.Stdin)
		if err != nil {
			fmt.Fprintln(d.Stderr, "managify: reading the script from stdin:", err)
			return ExitFailed
		}
		cmd = string(b)
	}
	if strings.TrimSpace(cmd) == "" {
		fmt.Fprint(d.Stderr, "managify: nothing to run: give a command or pipe a script on stdin\n")
		return ExitUsage
	}
	if *timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *timeout)
		defer cancel()
	}

	jd := job.Deps{Pool: d.Pool, Creds: d.Creds, DataDir: d.DataDir, Now: d.Now, JumpName: d.JumpName}
	spec := job.Spec{Command: cmd, Sudo: *sudo}
	prefix := len(servers) > 1
	var mu sync.Mutex // one line at a time across servers
	results := make([]job.Event, len(servers))
	var wg sync.WaitGroup
	for i, s := range servers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			job.Execute(ctx, jd, spec, s, func(ev job.Event) {
				mu.Lock()
				defer mu.Unlock()
				switch ev.Kind {
				case job.EvLine:
					w := d.Stdout
					if ev.Line.Stream == remote.Stderr {
						w = d.Stderr
					}
					if prefix {
						fmt.Fprintf(w, "%s | %s\n", s.Name, ev.Line.Text)
					} else {
						fmt.Fprintln(w, ev.Line.Text)
					}
				case job.EvWarn:
					fmt.Fprintf(d.Stderr, "managify: %s: %s\n", s.Name, ev.Text)
				case job.EvDone:
					results[i] = ev
				}
			})
		}()
	}
	wg.Wait()

	code := 0
	for i, s := range servers {
		res := results[i].Result
		switch {
		case res.Err != nil || res.Cancelled || res.ExitCode < 0:
			fmt.Fprintf(d.Stderr, "managify: %s: %s\n", s.Name, explain(ctx, d, s, res))
			if res.ExitCode > 0 {
				code = max(code, res.ExitCode)
			} else {
				code = ExitFailed
			}
		case res.ExitCode != 0:
			if prefix {
				fmt.Fprintf(d.Stderr, "managify: %s: exit code %d\n", s.Name, res.ExitCode)
			}
			code = max(code, res.ExitCode)
		}
	}
	if prefix && code != 0 && code != ExitFailed {
		code = 1
	}
	return code
}

// isTerminal reports whether r is an interactive terminal, where waiting for
// a script on stdin would just hang.
func isTerminal(r io.Reader) bool {
	f, ok := r.(interface{ Fd() uintptr })
	return ok && term.IsTerminal(int(f.Fd()))
}

// explain says why a run failed, with a hint when a prompt was declined.
func explain(ctx context.Context, d Deps, s inventory.Server, res remote.Result) string {
	if q, ok := d.Refuser.askedFor(s); ok {
		who := ""
		if q.Server.ID != s.ID {
			who = "jump host " + q.Server.Name + ": "
		}
		switch q.Kind {
		case sshx.PromptPassword:
			return who + "the login password is not saved. Save it in the Managify UI (e on the server), or switch the server to a key."
		case sshx.PromptPassphrase:
			return who + "the key " + q.Detail + " needs its passphrase. Load it into ssh-agent first (ssh-add)."
		case sshx.PromptSudo:
			return who + "the sudo password is not saved. In the Managify UI, press e and set Sudo password to saved."
		case sshx.PromptHostKey:
			return who + "the host key is not trusted yet (" + q.Detail + "). Connect once from the Managify UI to check and accept it."
		}
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "timed out."
	}
	if res.Err == nil {
		if res.Cancelled {
			return "cancelled."
		}
		return "the command ended without an exit status."
	}
	return friendly.Text(res.Err, s)
}

// find resolves "a,b,c" to saved servers, by name (any case) or ID.
func find(inv *inventory.Inventory, spec string) ([]inventory.Server, error) {
	var out []inventory.Server
	seen := map[string]bool{}
	for _, want := range strings.Split(spec, ",") {
		want = strings.TrimSpace(want)
		if want == "" {
			continue
		}
		var hit *inventory.Server
		for i, s := range inv.Servers {
			if strings.EqualFold(s.Name, want) || s.ID == want {
				hit = &inv.Servers[i]
				break
			}
		}
		if hit == nil {
			return nil, fmt.Errorf("no saved server named %q (see managify list)", want)
		}
		if !seen[hit.ID] {
			seen[hit.ID] = true
			out = append(out, *hit)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no server given")
	}
	return out, nil
}
