(() => {
  const servers = {
    "web-01": {
      name: "web-01",
      addr: "root@203.0.113.14",
      up: true,
      run: {
        cmd: "Run: systemctl is-active ssh && df -h /",
        lines: [
          "active",
          "Filesystem      Size  Used Avail Use% Mounted on",
          "/dev/vda1        40G   17G   22G  42% /",
          "# exit 0 · saved to ~/Managify/outputs/web-01/"
        ],
        exit: 0
      },
      upload: {
        cmd: "Upload: Caddyfile → /etc/caddy/ · then: systemctl reload caddy",
        lines: [
          "Caddyfile 100%",
          "Reloading Caddy configuration...",
          "# exit 0 · remembered /etc/caddy/ for next upload"
        ],
        exit: 0
      },
      download: {
        cmd: "Download: /var/log/nginx/error.log",
        lines: [
          "error.log 100% (48 KB)",
          "# saved to ~/Managify/downloads/web-01/error.log"
        ],
        exit: 0
      },
      snippets: {
        cmd: "Snippet: disk-check (df -h / && uptime)",
        lines: [
          "/dev/vda1        40G   17G   22G  42% /",
          "20:54:12 up 47 days,  3:11,  1 user,  load average: 0.40, 0.38, 0.31"
        ],
        exit: 0
      }
    },
    "db-01": {
      name: "db-01",
      addr: "ops@10.0.0.12 via web-01",
      up: true,
      run: {
        cmd: "Run: systemctl is-active ssh && df -h /",
        lines: [
          "# jumped via web-01 (pooled connection)",
          "active",
          "Filesystem      Size  Used Avail Use% Mounted on",
          "/dev/vda1        80G   44G   36G  55% /",
          "# exit 0 · saved to ~/Managify/outputs/db-01/"
        ],
        exit: 0
      },
      upload: {
        cmd: "Upload: Caddyfile → /etc/caddy/ · then: systemctl reload caddy",
        lines: [
          "# jumped via web-01",
          "Caddyfile 100%",
          "Reloaded unit cleanly."
        ],
        exit: 0
      },
      download: {
        cmd: "Download: /var/log/nginx/error.log",
        lines: [
          "# jumped via web-01",
          "error.log 100% (12 KB)",
          "# saved to ~/Managify/downloads/db-01/error.log"
        ],
        exit: 0
      },
      snippets: {
        cmd: "Snippet: disk-check (df -h / && uptime)",
        lines: [
          "/dev/vda1        80G   44G   36G  55% /",
          "20:54:12 up 112 days,  9:04,  0 users,  load average: 1.20, 1.05, 0.94"
        ],
        exit: 0
      }
    },
    "worker-01": {
      name: "worker-01",
      addr: "deploy@198.51.100.8",
      up: true,
      run: {
        cmd: "Run: systemctl is-active ssh && df -h /",
        lines: [
          "active",
          "Filesystem      Size  Used Avail Use% Mounted on",
          "/dev/vda1        40G   12G   28G  31% /",
          "# exit 0 · saved to ~/Managify/outputs/worker-01/"
        ],
        exit: 0
      },
      upload: {
        cmd: "Upload: Caddyfile → /etc/caddy/ · then: systemctl reload caddy",
        lines: [
          "Caddyfile 100%",
          "# saved remote folder /etc/caddy/"
        ],
        exit: 0
      },
      download: {
        cmd: "Download: /var/log/nginx/error.log",
        lines: [
          "error.log 100% (6 KB)",
          "# saved to ~/Managify/downloads/worker-01/error.log"
        ],
        exit: 0
      },
      snippets: {
        cmd: "Snippet: disk-check (df -h / && uptime)",
        lines: [
          "/dev/vda1        40G   12G   28G  31% /",
          "20:54:12 up 19 days, 14:22,  0 users,  load average: 0.80, 0.72, 0.68"
        ],
        exit: 0
      }
    },
    "backup-eu": {
      name: "backup-eu",
      addr: "backup@192.0.2.44",
      up: false,
      run: {
        cmd: "Run: systemctl is-active ssh && df -h /",
        lines: [
          "! auth needed (press R to re-enter passphrase or check OS keychain)"
        ],
        exit: 1
      },
      upload: {
        cmd: "Upload: Caddyfile → /etc/caddy/ · then: systemctl reload caddy",
        lines: [
          "! auth needed — upload skipped on backup-eu"
        ],
        exit: 1
      },
      download: {
        cmd: "Download: /var/log/nginx/error.log",
        lines: [
          "! auth needed — download skipped on backup-eu"
        ],
        exit: 1
      },
      snippets: {
        cmd: "Snippet: disk-check (df -h / && uptime)",
        lines: [
          "! auth needed (needs-action mark set until user retries)"
        ],
        exit: 1
      }
    }
  };

  let activeMode = "run";
  let sudoEnabled = true;
  let focusedRowIndex = 0;

  const prefersReducedMotion = () =>
    window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  const copyText = async (text) => {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text);
      return;
    }
    const area = document.createElement("textarea");
    area.value = text;
    area.style.position = "fixed";
    area.style.opacity = "0";
    document.body.appendChild(area);
    area.select();
    document.execCommand("copy");
    document.body.removeChild(area);
  };

  const bindCopyButtons = () => {
    const statusLive = document.getElementById("copy-status-live");
    document.querySelectorAll("[data-copy-target]").forEach((btn) => {
      const original = btn.textContent.trim();
      btn.addEventListener("click", async () => {
        const targetId = btn.getAttribute("data-copy-target");
        const el = document.getElementById(targetId);
        if (!el) return;
        try {
          await copyText(el.textContent.trim());
          btn.textContent = "COPIED";
          btn.classList.add("is-copied");
          if (statusLive) {
            statusLive.textContent = "Copied command to clipboard.";
          }
          window.setTimeout(() => {
            btn.textContent = original;
            btn.classList.remove("is-copied");
          }, 1800);
        } catch {
          if (statusLive) {
            statusLive.textContent = "Copy failed; select the command manually.";
          }
        }
      });
    });
  };

  const boardRows = Array.from(document.querySelectorAll(".board-row[data-server]"));
  const paneGrid = document.getElementById("run-panes-grid");
  const targetNote = document.getElementById("board-target-note");
  const modeTabs = Array.from(document.querySelectorAll(".mode-tab[data-mode]"));
  const sudoBtn = document.getElementById("sudo-toggle-btn");
  const boardKeyButtons = Array.from(document.querySelectorAll(".board-key-action[data-mode]"));

  const getSelectedIds = () => {
    const checked = boardRows
      .filter((row) => row.getAttribute("aria-checked") === "true")
      .map((row) => row.getAttribute("data-server"));
    if (checked.length > 0) return checked;
    const focused = boardRows[focusedRowIndex];
    return focused ? [focused.getAttribute("data-server")] : ["web-01", "db-01"];
  };

  const escapeHtml = (str) =>
    str
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");

  const renderPanes = () => {
    if (!paneGrid) return;
    const selectedIds = getSelectedIds();
    const shownIds = selectedIds.slice(0, 3);
    const isTabbed = selectedIds.length > 3;

    paneGrid.classList.toggle("is-single-pane", shownIds.length === 1);

    paneGrid.innerHTML = shownIds
      .map((id, idx) => {
        const srv = servers[id];
        const data = srv[activeMode];
        const cmdText = data.cmd;
        const statusLabel = srv.up ? `${srv.name} ✓ 0` : `${srv.name} ✗ auth needed`;
        const statusClass = srv.up ? "pane-server-ok" : "pane-server-err";
        const titleId = idx === 0 ? ' id="run-pane-left-title"' : idx === 1 ? ' id="run-pane-right-title"' : "";
        const bodyLines = data.lines
          .map((line) => {
            if (line.startsWith("#")) {
              return `<span class="log-note">${escapeHtml(line)}</span>`;
            }
            if (line.startsWith("!")) {
              return `<span class="log-err">${escapeHtml(line)}</span>`;
            }
            return escapeHtml(line);
          })
          .join("\n");

        return `
          <article class="run-pane">
            <div class="run-pane-head">
              <strong class="${statusClass}"${titleId}>${escapeHtml(statusLabel)}</strong>
              <span class="pane-cmd-label">${escapeHtml(cmdText)}${
                sudoEnabled && (activeMode === "run" || activeMode === "upload") ? "  (sudo)" : ""
              }</span>
            </div>
            <pre class="run-pane-body">${bodyLines}</pre>
          </article>
        `;
      })
      .join("");

    if (targetNote) {
      const checkedCount = boardRows.filter((r) => r.getAttribute("aria-checked") === "true").length;
      if (checkedCount === 0) {
        const cursorName = boardRows[focusedRowIndex]?.getAttribute("data-server") || "web-01";
        targetNote.textContent = `Sample hosts (synthetic): cursor target ${cursorName}. Up to 3 targets stack; 4+ switch to tabs.`;
      } else if (isTabbed) {
        targetNote.textContent = `Sample hosts (synthetic): ${checkedCount} selected · tabbed view (4+ targets).`;
      } else {
        targetNote.textContent = `Sample hosts (synthetic): ${checkedCount} selected · stacked panes. Up to 3 targets stack; 4+ switch to tabs.`;
      }
    }
  };

  const setFocusRow = (idx) => {
    focusedRowIndex = Math.max(0, Math.min(boardRows.length - 1, idx));
    boardRows.forEach((row, i) => {
      row.classList.toggle("is-focused", i === focusedRowIndex);
    });
  };

  const toggleRow = (row) => {
    const isChecked = row.getAttribute("aria-checked") === "true";
    const next = !isChecked;
    row.setAttribute("aria-checked", String(next));
    row.classList.toggle("is-selected", next);
    const box = row.querySelector(".check-box");
    if (box) box.textContent = next ? "[x]" : "[ ]";
    renderPanes();
  };

  const setMode = (mode) => {
    if (!["run", "upload", "download", "snippets"].includes(mode)) return;
    activeMode = mode;
    modeTabs.forEach((tab) => {
      tab.setAttribute("aria-selected", String(tab.getAttribute("data-mode") === mode));
    });
    boardKeyButtons.forEach((btn) => {
      btn.setAttribute("aria-pressed", String(btn.getAttribute("data-mode") === mode));
    });
    renderPanes();
  };

  boardRows.forEach((row, index) => {
    row.addEventListener("click", () => {
      setFocusRow(index);
      toggleRow(row);
    });
    row.addEventListener("keydown", (e) => {
      if (e.key === " " || e.key === "Enter") {
        e.preventDefault();
        setFocusRow(index);
        toggleRow(row);
      } else if (e.key === "ArrowDown" || e.key === "j") {
        e.preventDefault();
        const nextIdx = Math.min(boardRows.length - 1, index + 1);
        setFocusRow(nextIdx);
        boardRows[nextIdx].focus();
      } else if (e.key === "ArrowUp" || e.key === "k") {
        e.preventDefault();
        const prevIdx = Math.max(0, index - 1);
        setFocusRow(prevIdx);
        boardRows[prevIdx].focus();
      } else if (e.key === "r") {
        setMode("run");
      } else if (e.key === "u") {
        setMode("upload");
      } else if (e.key === "g") {
        setMode("download");
      } else if (e.key === "s") {
        setMode("snippets");
      }
    });
  });

  modeTabs.forEach((tab) => {
    tab.addEventListener("click", () => {
      setMode(tab.getAttribute("data-mode"));
    });
  });

  boardKeyButtons.forEach((btn) => {
    btn.addEventListener("click", () => {
      setMode(btn.getAttribute("data-mode"));
      const workflow = document.getElementById("workflow");
      if (workflow) {
        workflow.scrollIntoView({
          behavior: prefersReducedMotion() ? "auto" : "smooth",
          block: "nearest"
        });
      }
    });
  });

  if (sudoBtn) {
    sudoBtn.addEventListener("click", () => {
      sudoEnabled = !sudoEnabled;
      sudoBtn.setAttribute("aria-pressed", String(sudoEnabled));
      sudoBtn.textContent = sudoEnabled ? "ctrl+o sudo: ON" : "ctrl+o sudo: OFF";
      renderPanes();
    });
  }

  bindCopyButtons();
  setFocusRow(0);
  renderPanes();
})();
