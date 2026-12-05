package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/erfuun/managify/internal/inventory"
	"github.com/erfuun/managify/internal/secrets"
	"github.com/erfuun/managify/internal/sshtest"
	"github.com/erfuun/managify/internal/testkit"
)

type harness struct {
	env      *testkit.Env
	refuser  *Refuser
	dataDir  string
	out, err bytes.Buffer
}

func newHarness(t *testing.T) *harness {
	h := &harness{env: testkit.NewEnv(t), refuser: &Refuser{}, dataDir: t.TempDir()}
	h.env.Creds.Prompter = h.refuser
	return h
}

// add saves a password server for srv under name. With trust false its host
// key is left out of known_hosts; with save false its password is not saved.
func (h *harness) add(t *testing.T, srv *sshtest.Server, name string, trust, save bool) inventory.Server {
	t.Helper()
	s, err := h.env.Inv.Add(inventory.Server{Name: name, Host: srv.Host, Port: srv.Port,
		User: "root", Auth: inventory.AuthPassword, SavePassword: save})
	if err != nil {
		t.Fatal(err)
	}
	if trust {
		h.env.Trust(t, srv)
	}
	if save {
		h.env.Store.Set(secrets.LoginAccount(s.ID), testkit.Password)
	}
	return s
}

func (h *harness) main(t *testing.T, stdin string, args ...string) int {
	t.Helper()
	h.out.Reset()
	h.err.Reset()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return Main(ctx, Deps{
		Inv: h.env.Inv, Pool: h.env.Pool, Creds: h.env.Creds, Refuser: h.refuser,
		DataDir: h.dataDir, Now: time.Now, JumpName: h.env.Inv.JumpName,
		Stdin: strings.NewReader(stdin), Stdout: &h.out, Stderr: &h.err,
	}, args)
}

func echoServer(t *testing.T) *sshtest.Server {
	return testkit.Start(t, sshtest.Options{Exec: func(_ context.Context, cmd string, _ io.Reader, stdout, stderr io.Writer) int {
		switch {
		case strings.HasPrefix(cmd, "fail "):
			var code int
			fmt.Sscanf(cmd, "fail %d", &code)
			fmt.Fprintln(stderr, "failing")
			return code
		case strings.HasPrefix(cmd, "sleep"):
			time.Sleep(5 * time.Second)
			return 0
		}
		fmt.Fprintf(stdout, "ran: %s\n", strings.ReplaceAll(cmd, "\n", `\n`))
		fmt.Fprintln(stderr, "to stderr")
		return 0
	}})
}

func TestRunOneServer(t *testing.T) {
	h := newHarness(t)
	h.add(t, echoServer(t), "Spain", true, true)
	if code := h.main(t, "", "run", "spain", "uptime", "-p"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.err.String())
	}
	if h.out.String() != "ran: uptime -p\n" {
		t.Fatalf("stdout = %q", h.out.String())
	}
	if h.err.String() != "to stderr\n" {
		t.Fatalf("stderr = %q", h.err.String())
	}
}

func TestRunScriptFromStdin(t *testing.T) {
	h := newHarness(t)
	h.add(t, echoServer(t), "web", true, true)
	if code := h.main(t, "df -h\nfree -m\n", "run", "web"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.err.String())
	}
	if h.out.String() != `ran: df -h\nfree -m\n`+"\n" {
		t.Fatalf("stdout = %q", h.out.String())
	}
}

func TestRunPassesExitCode(t *testing.T) {
	h := newHarness(t)
	h.add(t, echoServer(t), "web", true, true)
	if code := h.main(t, "", "run", "web", "fail", "3"); code != 3 {
		t.Fatalf("exit %d, want 3", code)
	}
}

func TestRunSeveralServersPrefixesLines(t *testing.T) {
	h := newHarness(t)
	h.add(t, echoServer(t), "a", true, true)
	h.add(t, echoServer(t), "b", true, true)
	if code := h.main(t, "", "run", "a,b", "id"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.err.String())
	}
	got := h.out.String()
	for _, want := range []string{"a | ran: id\n", "b | ran: id\n"} {
		if !strings.Contains(got, want) {
			t.Fatalf("stdout %q lacks %q", got, want)
		}
	}
}

func TestRunSeveralServersOneFails(t *testing.T) {
	h := newHarness(t)
	h.add(t, echoServer(t), "a", true, true)
	h.add(t, echoServer(t), "b", true, true)
	if code := h.main(t, "", "run", "a,b", "fail", "7"); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if !strings.Contains(h.err.String(), "a: exit code 7") || !strings.Contains(h.err.String(), "b: exit code 7") {
		t.Fatalf("stderr = %q", h.err.String())
	}
}

func TestRunWithoutSavedPasswordFailsWithHint(t *testing.T) {
	h := newHarness(t)
	h.add(t, echoServer(t), "web", true, false)
	code := h.main(t, "", "run", "web", "id")
	if code != ExitFailed {
		t.Fatalf("exit %d, want %d", code, ExitFailed)
	}
	if !strings.Contains(h.err.String(), "login password is not saved") {
		t.Fatalf("stderr = %q", h.err.String())
	}
}

func TestRunRefusesUnknownHostKey(t *testing.T) {
	h := newHarness(t)
	h.add(t, echoServer(t), "web", false, true)
	if code := h.main(t, "", "run", "web", "id"); code != ExitFailed {
		t.Fatalf("exit %d, want %d", code, ExitFailed)
	}
	if !strings.Contains(h.err.String(), "the host key is not trusted yet") {
		t.Fatalf("stderr = %q", h.err.String())
	}
	if b, _ := os.ReadFile(h.env.KnownHosts); strings.Contains(string(b), "ssh-") {
		t.Fatalf("known_hosts gained an entry: %q", b)
	}
}

func TestRunSudo(t *testing.T) {
	h := newHarness(t)
	h.add(t, echoServer(t), "web", true, true)
	if code := h.main(t, "", "run", "-sudo", "web", "id"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.err.String())
	}
	if !strings.HasPrefix(h.out.String(), "ran: sudo ") || !strings.Contains(h.out.String(), "id") {
		t.Fatalf("stdout = %q", h.out.String())
	}
}

func TestRunNamesJumpHostWhenItsPasswordIsMissing(t *testing.T) {
	h := newHarness(t)
	jump := h.add(t, echoServer(t), "bastion", true, false)
	target := h.add(t, echoServer(t), "db", true, true)
	target.Jump = jump.ID
	if err := h.env.Inv.Update(target); err != nil {
		t.Fatal(err)
	}
	if code := h.main(t, "", "run", "db", "id"); code != ExitFailed {
		t.Fatalf("exit %d, want %d", code, ExitFailed)
	}
	if !strings.Contains(h.err.String(), "jump host bastion: the login password is not saved") {
		t.Fatalf("stderr = %q", h.err.String())
	}
}

func TestRunTimeout(t *testing.T) {
	h := newHarness(t)
	h.add(t, echoServer(t), "web", true, true)
	if code := h.main(t, "", "run", "-timeout", "300ms", "web", "sleep"); code != ExitFailed {
		t.Fatalf("exit %d, want %d", code, ExitFailed)
	}
	if !strings.Contains(h.err.String(), "timed out") {
		t.Fatalf("stderr = %q", h.err.String())
	}
}

func TestRunLogsLikeTheUI(t *testing.T) {
	h := newHarness(t)
	h.add(t, echoServer(t), "web", true, true)
	if code := h.main(t, "", "run", "web", "id"); code != 0 {
		t.Fatalf("exit %d", code)
	}
	logs, _ := filepath.Glob(filepath.Join(h.dataDir, "outputs", "web", "*"))
	if len(logs) != 1 {
		t.Fatalf("logs = %v", logs)
	}
}

func TestRunUsageErrors(t *testing.T) {
	h := newHarness(t)
	h.add(t, echoServer(t), "web", true, true)
	for _, args := range [][]string{
		{"run"},
		{"run", "nope", "id"},
		{"run", "web"}, // empty stdin
		{"run", "-bogus", "web", "id"},
		{"frobnicate"},
		{},
	} {
		if code := h.main(t, "", args...); code != ExitUsage {
			t.Errorf("%v: exit %d, want %d (stderr %q)", args, code, ExitUsage, h.err.String())
		}
	}
}

func TestList(t *testing.T) {
	h := newHarness(t)
	srv := echoServer(t)
	h.add(t, srv, "Spain", true, true)
	if code := h.main(t, "", "list"); code != 0 {
		t.Fatalf("exit %d", code)
	}
	lines := strings.Split(strings.TrimSpace(h.out.String()), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "NAME") {
		t.Fatalf("list = %q", h.out.String())
	}
	f := strings.Fields(lines[1])
	if f[0] != "Spain" || f[1] != fmt.Sprintf("%s:%d", srv.Host, srv.Port) || f[2] != "root" || f[3] != "password" || f[4] != "-" {
		t.Fatalf("row = %q", lines[1])
	}
}
