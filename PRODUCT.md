# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

Plain static HTML, CSS, and vanilla JS in `site/`, deployed to GitHub Pages via a GitHub Actions workflow.

## Users

Solo developers and self-hosters managing roughly 3 to 15 Linux VPS or homelab servers over SSH from Windows, Linux, or macOS. They know the shell and SSH, keep hosts across different providers or behind jump servers, and want one fast terminal interface instead of juggling scattered `~/.ssh/config` aliases, repetitive `ssh` / `scp` commands, or heavy fleet orchestration tools like Ansible.

## Product Purpose

Give one person a calm, dependable terminal UI to see every server's health at a glance, run commands across chosen servers side by side, jump into an interactive shell with one key, transfer files, and reuse everyday maintenance commands—without retyping usernames, IPs, ports, host details, or passwords.

Success for the landing page is a visitor immediately recognizing the real TUI workflow, trusting its security model (OS keychain + strict `known_hosts` verification), and running `go install github.com/erfuun/managify/cmd/managify@latest` or visiting the GitHub repository.

## Positioning

Purpose-built for a handful of servers rather than a thousand-node fleet: zero agent installation on target servers (anything over SSH with `sh` works), cross-platform single Go binary with native OS keychain support (Windows Credential Manager, macOS Keychain, Linux Secret Service), side-by-side live multi-server panes with automatic per-server output logs, upload-then-run deploy flows, and one-hop SSH jump hosts (`ssh -J`) sharing pooled connections.

## Operating Context

- Runs locally in the user's terminal via Bubble Tea (`cmd/managify`, Go 1.27+), connecting to remote Linux servers over SSH and SFTP.
- Stores server inventory and saved snippets in human-editable YAML (`servers.yaml`, `snippets.yaml`) in the OS config directory; never overwrites an unparseable config file.
- Saves per-server run logs to `~/Managify/outputs/<server>/` and downloads to `~/Managify/downloads/<server>/`.
- Shares `~/.ssh/known_hosts` with OpenSSH and reads the OS SSH agent before falling back to key files or keychain credentials.
- Target visitors read technical docs and GitHub READMEs directly and value exact keybindings, real terminal output, honest security boundaries, and zero-bloat tooling.

## Capabilities and Constraints

- **Live status probe**: Up/down state, 1-minute load average, RAM %, and disk % (`internal/tui/status.go`).
- **Multi-server command execution**: Select targets with `space` (or act on cursor row), run commands across servers simultaneously in stacked panes (up to 3) or tabbed panes (4+), cancel with `ctrl+c`, save finished runs as snippets with `ctrl+s` (`internal/tui/run.go`).
- **One-key interactive shell**: `enter` opens a full PTY SSH session (`internal/tui/list.go`, `internal/remote/shell.go`).
- **File transfers**: `u` uploads via SFTP with an optional post-upload command (remembers last remote directory, defaults to `/tmp/`); `g` downloads to `~/Managify/downloads/<server>/`.
- **Snippets & sudo**: Reusable command snippets (`s`), `ctrl+o` sudo toggle, password reuse on password servers, `none`/`saved`/`ask` sudo modes on key servers; sudo password written only to sudo's stdin.
- **One-hop jump hosts**: Reach private hosts (`user@host via <jump server>`) through a pooled connection to the bastion (`AllowTcpForwarding yes` required; one hop max).
- **Install constraint**: Requires Go 1.27 or later (`go install github.com/erfuun/managify/cmd/managify@latest`); prebuilt binary releases are not yet published in the repo, so no unverified binary download or Homebrew formula may be claimed.
- **No fabricated claims**: Do not invent user counts, star counts, benchmarks, testimonials, company logos, or unimplemented features.

## Brand Commitments

- Product name: **Managify** (`github.com/erfuun/managify`).
- Voice: Plain-spoken, crisp, honest about scope and caveats (e.g., best-effort cancel without PTY, single-hop jump hosts, Go 1.27+ install).

## Evidence on Hand

- `README.md`: Complete feature summary, install command, full keybinding tables, file locations, auth/sudo behavior, jump-host workflow, and security notes.
- `internal/tui/list.go`, `status.go`, `run.go`, `keys.go`, `styles.go`: Exact TUI layout, ANSI status format (`● up   load 0.4  RAM 38%  disk 42%`), pane titles (`✓ 0`, `✗ 1`), keybindings, and Lipgloss color indices (`12` blue title, `8` muted hints, `10` green up, `9` red down/errors, reverse cursor row).
- Absence: No screenshots, user quotes, benchmarks, or prebuilt release binaries exist in the repo; any terminal preview on the page uses realistic synthetic server names/metrics clearly presented as an example.

## Product Principles

1. **Handful over hyperscale**: Respect the reality of 3–15 servers instead of pretending to be fleet automation.
2. **Real TUI truth over marketing abstraction**: Show actual keys, status lines, and workflows from the binary.
3. **Security transparency**: State clearly how host keys, keychains, sudo stdin, and local file permissions (`0600`/`0700`) work.
4. **Zero-setup remote footprint**: Works on any Linux box reachable by SSH with `sh`—no daemon or agent to install.
