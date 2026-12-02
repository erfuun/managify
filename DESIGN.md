---
name: Managify
description: Swiss railway departure-board visual system pairing warm bone paper with deep slate telemetry frames, signal vermilion actions, and tabular monospace server state.
colors:
  vermilion: "#c8381c"
  vermilion-hover: "#ad2e15"
  vermilion-ink: "#ffffff"
  signal-up: "#55b95e"
  signal-down: "#e26f64"
  bone: "#f4f1ea"
  bone-soft: "#e9e4d8"
  bone-ink: "#f1f0eb"
  bone-prose: "#d7d5ce"
  bone-muted: "#a6a59e"
  rule-bone-soft: "#c9c3b6"
  slate: "#13171c"
  slate-deep: "#0f1216"
  slate-hover: "#1c2229"
  slate-focused: "#1d232b"
  rule-slate: "#2f3536"
  ink: "#090909"
  ink-muted: "#42403a"
typography:
  display:
    fontFamily: "\"Barlow Condensed\", sans-serif"
    fontSize: "clamp(44px, 5.38vw, 74px)"
    fontWeight: 700
    lineHeight: 0.92
    letterSpacing: "-0.005em"
  headline:
    fontFamily: "\"Barlow Condensed\", sans-serif"
    fontSize: "clamp(32px, 3.4vw, 48px)"
    fontWeight: 700
    lineHeight: 1
    letterSpacing: "0.005em"
  title:
    fontFamily: "\"Barlow Condensed\", sans-serif"
    fontSize: "20px"
    fontWeight: 700
    lineHeight: 1.2
    letterSpacing: "0.04em"
  action:
    fontFamily: "\"Barlow Condensed\", sans-serif"
    fontSize: "24px"
    fontWeight: 700
    lineHeight: 1.1
    letterSpacing: "0.02em"
  body:
    fontFamily: "\"Vazirmatn\", sans-serif"
    fontSize: "17px"
    fontWeight: 400
    lineHeight: 1.5
  mono:
    fontFamily: "\"JetBrains Mono\", monospace"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.55
  label:
    fontFamily: "\"JetBrains Mono\", monospace"
    fontSize: "13px"
    fontWeight: 400
    lineHeight: 1.4
rounded:
  xs: "2px"
  sm: "3px"
  md: "4px"
  full: "50%"
spacing:
  xs: "8px"
  sm: "12px"
  md: "20px"
  lg: "30px"
  xl: "clamp(56px, 8vh, 88px)"
  gutter: "clamp(18px, 2.69vw, 34px)"
components:
  button-primary:
    backgroundColor: "{colors.vermilion}"
    textColor: "{colors.vermilion-ink}"
    typography: "{typography.action}"
    rounded: "{rounded.sm}"
    padding: "12px 24px"
  button-primary-hover:
    backgroundColor: "{colors.vermilion-hover}"
  button-primary-copied:
    backgroundColor: "{colors.slate}"
    textColor: "{colors.signal-up}"
  button-secondary:
    backgroundColor: "{colors.bone}"
    textColor: "{colors.ink}"
    typography: "{typography.action}"
    rounded: "{rounded.sm}"
    padding: "12px 22px"
  button-secondary-hover:
    backgroundColor: "{colors.slate}"
    textColor: "{colors.bone-ink}"
  install-command:
    backgroundColor: "{colors.slate}"
    textColor: "{colors.bone-ink}"
    typography: "{typography.mono}"
    rounded: "{rounded.sm}"
    padding: "13px 20px"
  departure-board:
    backgroundColor: "{colors.slate}"
    textColor: "{colors.bone-ink}"
    typography: "{typography.mono}"
    rounded: "{rounded.md}"
  mode-tab:
    textColor: "{colors.bone-ink}"
    typography: "{typography.label}"
    rounded: "{rounded.xs}"
    padding: "9px 14px"
  mode-tab-active:
    backgroundColor: "{colors.vermilion}"
    textColor: "{colors.vermilion-ink}"
  key-cap:
    backgroundColor: "{colors.slate}"
    textColor: "{colors.bone-ink}"
    typography: "{typography.label}"
    rounded: "{rounded.xs}"
    padding: "3px 8px"
---

# Design System: Managify

## Overview

**Creative North Star: "The Swiss Departure Board"**

Managify's visual system translates the calm authority of a European railway timetable into an interactive terminal showcase for managing 3–15 Linux servers over SSH. Rather than mimicking glossy dark-mode SaaS dashboards or floating card grids, the page pairs a warm bone paper folio (`#f4f1ea`) with high-contrast deep signal slate telemetry boards (`#13171c`) that mirror the real Bubble Tea TUI's live status lines, multi-pane command output, and exact keybindings.

Every visual decision serves legibility and operational honesty: tabular monospace metrics align down vertical column hairlines, signal vermilion (`#c8381c`) marks only direct user actions and route arrows, and live green/red probe colors appear strictly for server health, exit codes, and `sudo` state. The shipped CSS aligns palette polarity directly with `comp-1.png` (`#f4f1ea` bone, `#13171c` slate, `#c8381c` vermilion, `#2f3536` slate rules) while retaining `4px` micro-rounded corners on structural dark frames (`site/styles.css`).

**Key Characteristics:**
- High-contrast polarity split between warm bone paper (`#f4f1ea`) documentation bands and deep signal slate (`#13171c` / `#0f1216`) terminal instruments
- Condensed uppercase grotesk signage (`Barlow Condensed`) paired with crisp `Vazirmatn` prose and tabular `JetBrains Mono` telemetry
- Zero drop shadows or blurs; structure relies entirely on `1px` and `1.5px` hairline rules and tonal surface polarity
- Restraint in signal color: vermilion (`#c8381c`) for primary actions, green (`#55b95e`) and coral red (`#e26f64`) strictly for live probe and execution states
- Self-hosted `.woff2` typography and pure HTML/CSS/vanilla JS with zero runtime dependencies

## Colors

The palette is built on an industrial warm-paper and deep-slate neutral polarity punctuated by a single vermilion action accent and two semantic terminal probe signals.

### Primary
- **Signal Vermilion** (`#c8381c`): Primary CTA button fills (`COPY INSTALL`, snippet `COPY`), active run-mode tab fill, route diagram arrows (`→`), text selection highlight, `:focus-visible` outlines (`2px`), and top-nav hover link color.
- **Signal Vermilion Deep** (`#ad2e15`): Hover state for vermilion primary buttons and snippet copy controls.
- **Vermilion Ink** (`#ffffff`): High-contrast text placed over vermilion fills and selection highlights.

### Secondary
- **Signal Up** (`#55b95e`): Live `"up"` server probe dots and labels, successful `✓ 0` pane headers, active `ctrl+o sudo: ON` toggle, active departure-board key actions, bastion route node border/text, copied button confirmation text, and dark-footer link hover.
- **Signal Down** (`#e26f64`): `"down (auth needed)"` hollow probe indicator and label, error pane headers (`✗ auth needed`), and `!` diagnostic lines inside run panes.

### Neutral
- **Bone Paper** (`#f4f1ea`): Primary page canvas, header background, and resting background of secondary bordered buttons (`VIEW SOURCE`, closing `OPEN REPOSITORY`).
- **Bone Soft** (`#e9e4d8`): Scrollbar track and inline `<code>` path pills inside the local files reference table.
- **Bone Ink** (`#f1f0eb`): Primary text, server identifiers, metrics, key-cap labels, and route nodes rendered on dark slate surfaces.
- **Bone Prose** (`#d7d5ce`): Multi-line explanatory prose and rule-list copy inside dark slate panels (jump host panel and closing install band).
- **Bone Muted** (`#a6a59e`): `via <jump>` tags, inactive command labels, `#` output log notes, inactive `sudo` toggle text, and footer metadata on dark surfaces.
- **Bone Soft Rule** (`#c9c3b6`): `1px` horizontal dividers between keybinding table rows, security list items, and file-location rows on light paper.
- **Deep Slate** (`#13171c`): Primary dark instrument surface for the departure board, run-panes frame, install command bar, jump-host panel, closing install section, and `key-cap` badges; also reused as `--rule-bone` for `1.5px` structural rules on bone paper.
- **Slate Deep** (`#0f1216`): Recessed dark sub-band used for the run-controls bar, jump-route strip, and install snippet boxes.
- **Slate Hover** (`#1c2229`): Hover row highlight inside the interactive departure board.
- **Slate Focused** (`#1d232b`): Active keyboard-cursor row highlight (`.is-focused`) inside the departure board.
- **Slate Rule** (`#2f3536`): `1px` internal hairlines separating departure-board cells, rows, run panes, jump-route nodes, and footer borders.
- **Carbon Ink** (`#090909`): Primary headings, body copy, navigation links, inline `<code>` in tables, and `2px` top border on the closing band.
- **Carbon Muted** (`#42403a`): Section summary paragraphs and security list descriptions on bone paper.

### Named Rules
**The Signal Discipline Rule.** Never use Signal Vermilion (`#c8381c`) for server health or status, and never use Signal Up (`#55b95e`) or Signal Down (`#e26f64`) for decorative brand accents; action chrome and telemetry truth never share hues.

**The Polarity Split Rule.** Light documentation bands live strictly on Bone Paper (`#f4f1ea`) with Carbon Ink (`#090909`), while live terminal artifacts, commands, and key caps live on Deep Slate (`#13171c` / `#0f1216`) with Bone Ink (`#f1f0eb`).

## Typography

**Display Font:** `Barlow Condensed` (600 and 700 self-hosted `.woff2`, `sans-serif` fallback)
**Body Font:** `Vazirmatn` (variable 300–600 self-hosted `.woff2`, `sans-serif` fallback)
**Label/Mono Font:** `JetBrains Mono` (variable 400–700 self-hosted `.woff2`, `monospace` fallback)

**Character:** Tight, uppercase condensed signage carries the architectural discipline of European station boards, balanced against clean geometric body copy and rigid tabular monospace metrics.

### Hierarchy
- **Display** (700, `clamp(44px, 5.38vw, 74px)`, `0.92` line-height, `-0.005em` tracking): Uppercase hero headline (`max-width: 700px`) anchoring the first viewport.
- **Headline** (700, `clamp(32px, 3.4vw, 48px)`, `1` line-height, `0.005em` tracking): Uppercase section titles (`Keybindings`, `Jump Hosts, Auth & Local Files`) and closing install headline (`clamp(36px, 4vw, 56px)`, `0.96` line-height).
- **Title** (700, `20px`–`26px`, `1.1`–`1.2` line-height, `0.04em` tracking on column heads): Uppercase sub-headings for timetable columns (`20px`), files table headers (`20px`), security feature headings (`21px`), and the jump-host panel title (`26px`).
- **Action** (700, `24px`, `1.1` line-height, `0.02em` tracking): Uppercase button labels (`COPY INSTALL`, `VIEW SOURCE`), dropping to `22px` on mobile and `16px` on compact snippet copy buttons.
- **Body** (400, `17px` base / `18px` top nav links / `clamp(17px, 1.72vw, 22px)` hero subcopy / `16px` dense list & table cells, `1.4`–`1.55` line-height): Explanatory copy and technical notes (`max-width: 56ch` in dark install prose, `560px` in section summaries).
- **Mono** (400–700, `13px`–`22px` responsive, `1.35`–`1.55` line-height): Install command strip (`clamp(13px, 1.5vw, 19px)`), departure-board cells (`clamp(14px, 1.65vw, 22px)` at `1.35` line-height with `tabular-nums`), departure-board key footer (`clamp(13.5px, 1.5vw, 20px)` at `1.35` line-height), run-pane titles (`clamp(16px, 1.7vw, 22px)` at `1.35` line-height), run-pane body (`14px` at `1.55` line-height), and snippet boxes (`14px`).
- **Label** (400–500, `13px`–`13.5px`, `1.4` line-height): Run-pane command labels (`13.5px`), run-mode tabs, `ctrl+o` sudo toggle, `key-cap` badges, and log retention hints (`13px`).

### Named Rules
**The Tabular Telemetry Rule.** All server rows, load/RAM/disk metrics, and command output panes use `JetBrains Mono` with `font-variant-numeric: tabular-nums` so numbers align vertically across rows without jitter.

**The Condensed Signpost Rule.** `Barlow Condensed` at weight `700` and uppercase is reserved strictly for structural wayfinding—wordmark, section headings, sub-headers, and primary CTA buttons—never for multi-sentence prose.

## Layout

The page runs edge-to-edge across the viewport using a single fluid horizontal gutter (`--gutter: clamp(18px, 2.69vw, 34px)`) rather than a narrow centered card wrapper, preserving the breadth of a station departure board. Above the fold, the `header-inner` bar (`20px var(--gutter)` padding) sits over a `1.5px` full-bleed bottom rule, followed by the flush-left hero (`clamp(32px, 5.2vh, 46px)` top padding), `12px`-offset subcopy, `22px`-offset 3-column `action-strip` (`minmax(0, 1fr) auto auto`, `10px` gap), the 6-column `departure-board` (`clamp(32px, 6.4vh, 56px)` top margin), and the upper edge of the 2-column `run-panes-frame` peeking at the fold (`30px` below).

Below the fold, `content-section` bands step down with `clamp(56px, 8vh, 88px)` top spacing and `1.5px` baseline section headers (`section-head`). Content organizes into strict 2-column grids: `timetable-grid` (`repeat(2, minmax(0, 1fr))`, `36px` column gap), `security-split` (`1.05fr` dark jump-host panel beside `1fr` light security list, `28px` gap), and `install-close-grid` (`1.2fr` prose beside `1fr` stacked command snippets, `36px` gap).

Two responsive breakpoints adapt density cleanly:
- **Tablet (`max-width: 1024px`)**: Departure board tightens column proportions and drops cell text to `14px`; `security-split` and `install-close-grid` collapse to single-column stacks.
- **Mobile (`max-width: 760px`)**: `action-strip`, `run-panes-grid`, and `timetable-grid` stack to `1fr`; departure-board rows collapse from horizontal 6-cell tracks into stacked single-column rows (`padding: 12px 14px`) without vertical cell dividers; `key-table` and `files-table` headers and cells stack vertically (`display: block; width: 100%`).

**The Rule-Separated Band Rule.** Spatial grouping is established through generous vertical breathing room (`clamp(56px, 8vh, 88px)` between sections) and `1px`/`1.5px` full-width hairlines rather than wrapping light-surface sections inside extra card boxes.

## Elevation & Depth

This system uses **zero `box-shadow` and zero backdrop blur**. Depth and containment are achieved strictly through matte surface polarity—dark `#13171c` telemetry blocks and `#0f1216` recessed control bars resting cleanly on `#f4f1ea` bone paper—reinforced by `1px` and `1.5px` structural rules (`#13171c`, `#c9c3b6`, `#2f3536`). Interactive focus and hover states shift surface tone (`#1c2229` on hover, `#1d232b` on focused departure-board row) or swap fill polarity rather than lifting elements with shadows.

**The Zero-Shadow Flatness Rule.** Never add `box-shadow`, glow effects, or translucent glass layers to any panel, button, or terminal frame; elevation is strictly tonal and rule-bound.

## Shapes

Form language is crisp, machined, and nearly rectilinear, using micro-radii scaled strictly to component tier:
- **Structural Dark Frames (`4px`)**: `.departure-board`, `.run-panes-frame`, and `.jump-panel` use a subtle `4px` outer corner radius with `overflow: hidden` so internal `1px` hairlines meet the frame cleanly. *(Note: the earlier surface brief proposed `0px` on structural frames; the shipped build uses `4px`.)*
- **Action Strip & Snippet Controls (`3px`)**: `.install-command`, `.copy-install-btn`, `.view-source-btn`, and `.snippet-box` use a `3px` radius and `1px`–`1.5px` crisp borders.
- **Micro Utility Controls (`2px`)**: `.mode-tab`, `.sudo-toggle`, `.key-cap`, and `.snippet-copy` use a near-square `2px` radius.
- **Status Indicators (`50%`)**: Circular `11px × 11px` probe dots (`.status-dot-up` filled green, `.status-dot-down` `1.5px` hollow coral red stroke) are the only rounded shapes in the system.

## Components

Components are tactile, keyboard-literate, and built from raw CSS rules with fast `120ms`–`140ms ease-out` color transitions (collapsed to `0.01ms` under `prefers-reduced-motion: reduce`).

### Buttons
- **Shape:** Micro-chamfered `3px` radius for primary/secondary CTAs (`2px` for compact snippet copy buttons).
- **Primary (`COPY INSTALL`):** Solid Signal Vermilion (`#c8381c`) fill with white (`#ffffff`) uppercase `Barlow Condensed` (`24px`, `700`), `1.5px solid #c8381c` border, `12px 24px` padding, `min-height: 58px`, `min-width: 170px`.
- **Hover / Focus / Copied:** Hover darkens fill to `#ad2e15` over `140ms ease-out`. Focus-visible applies a `2px solid #c8381c` outline with `2px` offset. When `.is-copied` is active (`1800ms`), fill flips to Deep Slate (`#13171c`) with Signal Up (`#55b95e`) text.
- **Secondary (`VIEW SOURCE` / `OPEN REPOSITORY`):** Bone Paper (`#f4f1ea`) fill with Carbon Ink (`#090909`) text and `1.5px solid #13171c` border (`12px 22px` padding, `min-height: 58px`, `min-width: 168px`). Hover inverts cleanly to `#13171c` fill with `#f1f0eb` text (`OPEN REPOSITORY` on dark footer inverts to vermilion `#c8381c` on hover).
- **Compact Snippet Copy (`COPY`):** `8px 14px` padding, `16px` uppercase `Barlow Condensed`, `border-radius: 2px`, vermilion fill with `#ad2e15` hover.

### Install Command & Snippet Boxes
- **Style:** `.install-command` renders on `#13171c` with `1.5px solid #13171c`, `3px` radius, `13px 20px` padding, `min-height: 58px`, single-line horizontal scroll (`#f7f6f5` monospace text, `clamp(13px, 1.5vw, 19px)`). Below the fold, `.snippet-box` sits on `#0f1216` with `1px solid #2f3536`, `3px` radius, `14px 16px` padding, wrapping long commands with `overflow-wrap: anywhere`.

### Departure Board
- **Corner Style & Background:** `4px` radius on `#13171c` with `1px solid #13171c` border.
- **Structure:** `.board-rows` (`16px 12px 0` padding) houses interactive `role="option"` rows divided by `1px solid #2f3536` horizontal and vertical cell hairlines (`4px 14px` cell padding), followed by `.board-footer` (`15px 22px 17px` padding) containing interactive key-action triggers (`space select`, `enter shell`, `r run`, `u upload`, `g download`, `s snippets`).
- **States:** Row hover shifts to `#1c2229` (`120ms ease-out`); keyboard-focused row (`.is-focused`) shifts to `#1d232b`; ASCII `[x]` / `[ ]` checkboxes toggle selection; footer key actions highlight green (`#55b95e`) with `4px` underline offset when `aria-pressed="true"` or hovered.

### Side-by-Side Run Panes & Mode Controls
- **Container:** `.run-panes-frame` (`4px` radius, `#13171c`) displays 1–3 stacked panes in `.run-panes-grid` separated by `1px solid #2f3536` vertical dividers (`16px 20px` head padding, `16px 20px 20px` body padding), followed by `.run-controls-bar` on `#0f1216` (`14px 20px` padding) and `.run-log-hint` (`12px 20px`) carrying the live selection/synthetic-sample status (`#board-target-note`) and snippet save hint (`ctrl+s`).
- **Mode Tabs & Sudo Toggle:** `.mode-tab` and `.sudo-toggle` use `2px` radius, `9px 14px` padding, `13px` `JetBrains Mono`, and `1px solid #2f3536` borders. Active mode tab (`aria-selected="true"`) fills solid Signal Vermilion (`#c8381c`) with white text; active `ctrl+o sudo: ON` toggle (`aria-pressed="true"`) shifts border and label to Signal Up (`#55b95e`).

### Keybinding Timetable & Key Caps
- **Timetable:** `.key-table` uses `1px solid #c9c3b6` row dividers with `12px 0` cell padding and a fixed `165px` key column (collapsing to stacked full-width blocks below `760px`).
- **Key Caps:** Inline `.key-cap` badges render on `#13171c` with `#f1f0eb` `13px` `JetBrains Mono`, `3px 8px` padding, and `2px` radius.

### Navigation
- **Header & Footer:** Full-width `.site-header` (`20px var(--gutter)` padding, `1.5px solid #13171c` bottom hairline) places the `32px` uppercase `MANAGIFY` wordmark opposite `18px` `Vazirmatn` links (`gap: clamp(16px, 2.2vw, 30px)`); hover shifts link color to `#c8381c` with `5px` underline offset. `.site-footer` sits inside the dark closing band above a `1px solid #2f3536` rule, turning links `#55b95e` on hover.

## Do's and Don'ts

### Do:
- **Do** preserve the bone paper (`#f4f1ea`) and deep slate (`#13171c`) polarity split so documentation reads cleanly on light paper while TUI samples stay authentic on dark slate.
- **Do** use `JetBrains Mono` with `font-variant-numeric: tabular-nums` and `1px` cell hairlines for every multi-host list or command output pane.
- **Do** reserve Signal Vermilion (`#c8381c`) strictly for primary actions, active mode tabs, focus rings, and route arrows, and reserve `#55b95e` / `#e26f64` strictly for live server or command states.
- **Do** separate page sections with `clamp(56px, 8vh, 88px)` spacing and `1.5px` full-width horizontal rules rather than nesting light content inside extra card borders.
- **Do** honor `prefers-reduced-motion: reduce` by collapsing transitions to `0.01ms` and resetting `scroll-behavior` to `auto`.

### Don't:
- **Don't** add `box-shadow`, glow halos, gradients, or frosted-glass blurs to frames, buttons, or terminal panes.
- **Don't** introduce external icon font libraries or decorative emoji in place of Managify's real TUI symbols (`[x]`, `[ ]`, `✓ 0`, `✗`, `→`, and `11px` CSS status dots).
- **Don't** wrap light-background sections (keybindings, security list, files table) in dark cards or rounded containers.
- **Don't** let `Barlow Condensed` drift into multi-sentence body prose or drop below `700` weight on headings and buttons.
- **Don't** fabricate server counts, stars, benchmarks, or install methods outside verified `go install` commands.
