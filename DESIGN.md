# shmate — TUI Design Specification

> **Scope** · Target behavior for shmate. See the [runnable features](README.md) and [implementation roadmap](docs/ROADMAP.md) for current status.\
> **Target Stack:** Go (`Bubble Tea` + `Lip Gloss`)  
> **Environment:** Linux terminal over SSH (monospace character grid)

---

## 1. Design Principles & Guardrails

### Core Tenets
1. **Shell First (`>= 65%` Default Viewport Budget):** The real interactive terminal is always the primary anchor. Panels assist the shell and never crowd it out.
2. **Monospace Grid Honesty:** Every element aligns strictly to integer character cells (`cols × rows`). No fractional spacing, no fake shadows, no simulated GUI cards.
3. **Minimal Chrome:** Use whitespace, 1-cell shared hairlines (`│`, `─`), and text attributes (`Bold`, `Faint`, `Reverse`) instead of 4-sided boxes around every widget. Never nest borders.
4. **Zero-Friction Pass-Through:** Keystrokes go directly to the terminal when it has focus. Switching to or toggling panels uses explicit, non-conflicting shortcuts (detailed in Section 6).
5. **SSH Resilience:** Minimize full-screen repaints, avoid idle animations, keep layouts usable over high-latency connections, and provide clean ASCII fallbacks (`|`, `-`, `+`) when UTF-8 box drawing is unavailable.

### Explicit Anti-Patterns (Do Not Use)
- Rounded card frames (`╭─╮`) or heavy double-line borders (`╔═╗`) around panels.
- Large ASCII banners, multi-row headers, or web-style KPI dashboard tiles.
- Gradients, drop shadows, graphical button pills, or decorative emoji (wide glyphs break SSH cell alignment).
- Hardcoded full-screen background fills that override the user's transparent or light terminal theme.

### Terminal Size Floors & Graceful Degradation
| Tier | Dimensions | Behavior |
| :--- | :--- | :--- |
| **Narrow (Fallback)** | `< 80×24` | Auto-collapse all panels; keep 100% terminal + 1-line bottom bar with `narrow` flag. |
| **Baseline (Minimum)** | `80×24` | A right panel or bottom drawer opens in compact mode with one framed row of shortcuts. |
| **Standard (Target)** | `120×36` | Terminal (`~68–75%`) + 1 docked panel in `normal` density. |
| **Wide** | `>= 160×45` | Supports stacked secondary panels or `expanded` inspection views while preserving `>= 60%` terminal area. |

---

## 2. Visual System (ANSI & Lip Gloss Tokens)

### Color Strategy
- **Baseline:** 16-color ANSI palette (`0–15`) with `lipgloss.NoColor{}` on default surfaces so shmate inherits the user's SSH terminal theme seamlessly.
- **Optional TrueColor Enhancement:** Soft hex fallbacks may be enabled when `COLORTERM=truecolor` is detected, strictly for subtle selection highlight and accent tuning.
- **`NO_COLOR` / Monochrome Rule:** Every semantic state (active pane, selected row, warning, error) must also have a structural or attribute cue (`▸`, `▎`, `Bold`, `Reverse`, `!`).

### Semantic Color Tokens
| Token | 16-Color ANSI | TrueColor (Optional) | `NO_COLOR` Fallback | Usage |
| :--- | :--- | :--- | :--- | :--- |
| `bg.terminal` | `NoColor` (inherit) | `NoColor` (inherit) | `NoColor` | Main terminal & panel canvas |
| `bg.select` | `Reverse(true)` | `#242933` (bg) | `Reverse(true)` | Selected list row / active item |
| `fg.primary` | `NoColor` (inherit) | `NoColor` (inherit) | Default | Primary text & values |
| `fg.muted` | ANSI `8` | `#7A828E` | Default | Labels, timestamps, inactive hints |
| `border.inactive` | ANSI `8` | `#3A414E` | Visible rule | Inactive shared hairline divider |
| `border.active` | ANSI `6` (Cyan) | `#5FD7D7` | `Bold(true)` | Active panel divider / indicator |
| `accent.primary` | ANSI `6` (Cyan) | `#5FD7D7` | `Bold + Underline` | Active panel badge, key hints, active tab |
| `status.ok` | ANSI `2` (Green) | `#6CCF7F` | `•` / `OK` | Healthy services, listening ports, low usage |
| `status.warn` | ANSI `3` (Yellow) | `#E5C07B` | `!` / `WARN` | High disk/CPU (`>= 75%`), caution states |
| `status.err` | ANSI `1` (Red) | `#E06C75` | `×` / `ERR` | Critical thresholds (`>= 90%`), failed ops |
| `status.info` | ANSI `12` (Bright blue) | `#61AFEF` | Arrow and `DIR` | Folders |

### Monospace Text Hierarchy
- **Panel Header (1 line max):** `Bold`, concise title + shortcut index (e.g. `▸ [1] FILES` when active, `  [1] FILES` when inactive).
- **Primary Data / Names:** Default weight, default foreground.
- **Secondary Metadata (sizes, PIDs, paths, key descriptions):** `fg.muted` with normal intensity.
- **Focused / Selected Row:** Left accent bar `▎` + `bg.select` (or `Reverse`).
- **Shortcut Keycaps (Inline Text Only):** Plain high-contrast text without boxed buttons, e.g. `^Space` or `Alt+1` in `accent.primary` followed by muted label `files`.

### Dividers, Spacing & Glyphs
- **Shared Hairlines (No Individual Boxes):** Separate panes with a single shared `│` (vertical) or `─` (horizontal) rule. Saves 2 columns and 2 rows per panel compared to boxed layouts.
- **Inner Padding:** `Padding(0, 1)` (1-cell left/right breathing room, 0 vertical waste).
- **Allowed Single-Width Glyphs Only:**
  - Focus / Selection: `▸` (active), `▎` (active left bar)
  - Disclosure / Tree: `▾` (expanded), `▸` (collapsed), `├`, `└`
  - Status / Indicators: `●` (active/listening), `○` (idle/stopped), `!` (warn), `×` (error)
  - Progress / Bars (Compact Inline): 8-cell Unicode blocks `▓`/`░` or `━`/`─` (e.g. `▓▓▓▓▓░░░ 64%`) — ASCII fallback `#####--- 64%`.

---

## 3. Layout Architecture (Opt-In Splits — 3 Alternatives)

### Split-First & Dynamic Tab Philosophy
- **Default Startup (Zero Split / Pure Terminal):** The shell uses the full width. At 80×24 and above the footer reserves three rows, including its two border lines. Smaller windows use a single unframed row.
- **Dynamic On-Demand Panel Tabs (Inside the Split):** Auxiliary panels (`Files`, `Sys`, `Ports`, `Disk`, `Cmds`) are **not** all permanently stacked in a static 5-tab bar. The terminal stays fixed as the dominant main pane (left or top), while the split starts empty (hidden):
  - Opening your first panel (e.g. `^G 1` for `FILES`, or `^G +` quick picker) opens the split containing **only that 1 tab** (`▸ FILES  +`).
  - Opening additional panels (`^G 3` for `PORTS`, `^G 2` for `SYS`, etc.) **appends them dynamically as new tabs** inside the split (`FILES  ▸ PORTS  SYS  +`). Opening an existing panel selects its tab. Opening a tab or changing the layout preserves keyboard focus. Use `^G Tab` to move input to the panel.
  - Closing a tab (`x` inside panel or `^G x`) removes only that tab. **Closing the last remaining tab automatically collapses the split** and returns immediately to 100% pure terminal.
- **Chrome Budget:** One framed shortcut row spans the bottom. Each open pane has one tab header. No double borders, no row divider lines, no redundant headers inside the terminal pane.

```text
DEFAULT STATE — PURE TERMINAL (0 Splits Open, 100% Shell)
ubuntu@prod-eu-01:/etc/nginx$ nginx -t
nginx: the configuration file /etc/nginx/nginx.conf syntax is ok
nginx: configuration file /etc/nginx/nginx.conf test is successful
ubuntu@prod-eu-01:/etc/nginx$ ▌
┌────────┬─────────────────────────────────────────────────────────────────────┐
│ ▸ TERM │           Press Ctrl+G for the menu, then  1 Files  q Quit          │
└────────┴─────────────────────────────────────────────────────────────────────┘
```

---

### Layout A — Right Vertical Split (`^G v` · Default Split)
- **Placement:** Dominant real terminal on the left (`70%`), single collapsible inspector split on the right (`30%`), separated by one shared hairline `│`.
- **Best For:** Day-to-day SSH work — browsing files, checking ports, or reading command references while running shell commands side by side.
- **Anti-Clutter Rule:** Right pane shows **only currently opened dynamic tabs** on one single header line (e.g. `▸ FILES   PORTS   +`), never cluttering the bar with unopened panels. Plain tabular rows with zero horizontal row rules.

```text
LAYOUT A — RIGHT VERTICAL SPLIT (70% Terminal │ 30% Dynamic Tab Split)
  ubuntu@prod-eu-01:/etc/nginx$ nginx -t            │ ▸ FILES   PORTS   +
  nginx: /etc/nginx/nginx.conf syntax is ok         │ /etc/nginx                      4d 9f RO
  ubuntu@prod-eu-01:/etc/nginx$ ss -tulnp | grep 44 │   conf.d/                     4.0K   rwxr-x
  tcp LISTEN 0 511 0.0.0.0:443 0.0.0.0:*            │   sites-available/            4.0K   rwxr-x
  ubuntu@prod-eu-01:/etc/nginx$ ▯                   │   sites-enabled/              4.0K   rwxr-x
                                                    │ ! ssl/                        -      rwx---
                                                    │   fastcgi_params              1.1K   rw-r--
                                                    │   mime.types                  5.2K   rw-r--
                                                    │ ▎ nginx.conf                  2.4K   rw-r--
                                                    │   proxy_params                180B   rw-r--
┌─────────────────────┬────────────────────────────────────────────────────────────────────────────┐
│ ▸ FILES  prod-eu-01 │      Esc Terminal  Tab Next  Up/Down Move  r Refresh  + Add  x Close       │
└─────────────────────┴────────────────────────────────────────────────────────────────────────────┘
```

---

### Layout B — Bottom Horizontal Split (`^G h` · Wide-Output / Log Friendly)
- **Placement:** Full-width terminal above a compact drawer. Reserve a 1-row divider, then allocate 28% of remaining body rows to the drawer, clamped to 7–12 rows.
- **Best For:** Reading wide logs (`journalctl`, `tail -f`, `docker ps`, `ss -tulnp`) without line wrapping, while keeping live telemetry or quick lists visible underneath.
- **Drawer Modes:** The current drawer shows a single full-width panel. The 3-column overview below is a future option at widths of at least 120 columns.

```text
LAYOUT B — BOTTOM HORIZONTAL SPLIT (100%×72% Terminal ─ 100%×28% Compact Split)
  ubuntu@prod-eu-01:/var/log/nginx$ tail -n 4 error.log
  2026/12/12 18:38:01 [notice] 1408#1408: signal process started
  2026/12/12 18:39:14 [warn]   1409#1409: *8412 upstream response buffered to /var/cache/nginx/proxy_temp/4/01
  2026/12/12 18:40:02 [notice] 1409#1409: *8419 client closed connection, client: 172.16.4.22
  ubuntu@prod-eu-01:/var/log/nginx$ ▌
────────────────────────────────────────────────────────────────────────────────────────────────────
  ▸ SYS (/proc)           4vCPU │   PORTS (LISTEN)       4 open │   FILES [RO] /var/log/nginx
  CPU  ▓▓▓░░░░░  38%  0.42      │ tcp 0.0.0.0:22       912/sshd │   access.log             42.1M
  RAM  ▓▓░░░░░░  4.2/16G (26%)  │ tcp 0.0.0.0:80     1408/nginx │ ▎ error.log               1.8M
  DISK ▓▓▓▓▓▓░░  199/256G (78%) │ tcp 0.0.0.0:443    1408/nginx │   access.log.1          128.0M
  NET  eth0 ↓1.4M/s ↑420K/s     │ tcp 127.0.0.1:5432 1190/pg    │   error.log.1             412K
┌───────────────────┬──────────────────────────────────────────────────────────────────────────────┐
│ ▸ SYS  prod-eu-01 │                    Esc Terminal  Tab Next  + Add  x Close                    │
└───────────────────┴──────────────────────────────────────────────────────────────────────────────┘
```

---

### Layout C — Dual Stacked Split (`^G s` · Wide Terminal Workbench)
- **Placement:** Dominant real terminal on the left (`60%` width), right column (`40%` width) split horizontally into **two independent stacked panes** (Top `50%` ─ Bottom `50%`).
- **Best For:** Deep debugging or inspection on wide screens (`>= 140–160 cols`) — e.g., `FILES` or `CMDS` on top + read-only file `PREVIEW` or `PORTS`/`SYS` on bottom.
- **Independent Collapse:** Closing either right pane (`^G x`) automatically degrades Layout C back into Layout A; closing the remaining pane returns to Pure Terminal.
- **Single-Column Guardrail:** Neither stacked pane may sub-split into nested left/right sub-columns below `180 cols`, preventing unreadable narrow text strips.

```text
LAYOUT C — DUAL STACKED SPLIT (60% Terminal │ 40% Top Split ─ Bottom Split)
  ubuntu@prod-eu-01:~$ systemctl status postgresql  │ ▸ 5:CMDS  [/sock]             INFO ONLY
  ● postgresql.service - PostgreSQL RDBMS           │ ▎ ss -tulnp               listening + PIDs
     Loaded: loaded (enabled)                       │   ss -s                   socket summary
     Active: active (running) since 42d ago         │   lsof -i :5432           port owner lookup
  ubuntu@prod-eu-01:~$ ▌                            │   ─ -t -u TCP/UDP · -l listen · -n numeric
                                                    ├──────────────────────────────────────────
                                                    │   1:PREVIEW  /etc/nginx/nginx.conf   1-6/64
                                                    │   1 │ user www-data;
                                                    │   2 │ worker_processes auto;
                                                    │   3 │ pid /run/nginx.pid;
                                                    │   4 │ error_log /var/log/nginx/error.log;
                                                    │   5 │ events { worker_connections 1024; }
┌────────────────────┬─────────────────────────────────────────────────────────────────────────────┐
│ ▸ CMDS  prod-eu-01 │    Esc Terminal  Tab Switch pane  [ ] Tabs  Up/Down Move  + Add  x Close    │
└────────────────────┴─────────────────────────────────────────────────────────────────────────────┘
```

---

### Breakpoints & Terminal-Dominance Ratios
| Terminal Size | Default (0 Split) | Layout A (Right) | Layout B (Bottom) | Layout C (Dual Stacked) |
| :--- | :--- | :--- | :--- | :--- |
| **`< 80×24`** | `100%` Term | Disabled (auto-collapse) | Disabled (auto-collapse) | Disabled (auto-collapse) |
| **`80×24` (Min)** | `80×21` | 53 + 1 + 26 columns, compact | 13 + 1 + 7 rows | Falls back to A |
| **`120×36` (Target)** | `120×33` | 84 + 1 + 35 columns, compact Files | 24 + 1 + 8 rows | 74 + 1 + 45 columns, two 16-row panes |
| **`160×45` (Wide)** | `160×42` | 112 + 1 + 47 columns | 30 + 1 + 11 rows | 101 + 1 + 58 columns, expanded |

> **Hard Ratio Rule:** After reserving the footer, keep at least 60% of the remaining area and at least 50 columns × 12 rows for the terminal in split modes. Below 120 columns, C falls back to A and input follows the visible pane. Below 80 columns or 24 rows, hide all panels and return focus to the terminal. Retain tabs across resize. Restoring space alone never steals terminal focus.

---

## 4. View Density States (`compact` / `normal` / `expanded`)

Cycle `auto → compact → normal → expanded → auto` with `^G d`. Automatic density uses the full pane width including padding. The bottom drawer defaults to compact regardless of width. Files also uses compact rows in panes narrower than 44 columns. A manual choice takes precedence in every layout.

| Density | Trigger / Target Width | Goal | Chrome & Columns |
| :--- | :--- | :--- | :--- |
| **`compact`** | `< 34 cols` or Bottom Strip (`Layout B`) | Glanceable pulse, zero wrapping | 1–2 essential fields per row (e.g. `name + size`, `port + proc`). No column headers, no inline descriptions. |
| **`normal`** | `34–54 cols` (Default in `Layout A`) | Balanced daily inspection | Primary columns + 1-line inline filter/status when active. Truncates long names with middle/end ellipsis (`…`). |
| **`expanded`** | `>= 55 cols` or Focused Detail (`Enter` / `Layout C`) | Deep read-only inspection | Full metadata columns (owner, mtime, PID/bind addr, flag breakdown, or 64 KiB read-only file preview). |

### Density Progression Example (`FILES` Panel)
```text
COMPACT (26c)             NORMAL (38c)                        EXPANDED (58c)
  conf.d/          4.0K     conf.d/          4.0K   rwxr-x      conf.d/          4.0K  drwxr-xr-x  root   Dec 10 09:40
▎ nginx.conf       2.4K   ▎ nginx.conf       2.4K   rw-r--    ▎ nginx.conf       2.4K  -rw-r--r--  root   Dec 10 09:42
! ssl/                -   ! ssl/                -   rwx---    ! ssl/                -  drwx------  root   [EACCES]
```

> **Truncation Rule:** Never wrap table rows onto a second line. Clip right-aligned numeric columns never; truncate left-aligned name/path columns cleanly with `…` so row height is strictly `1` character cell.

---

## 5. Panel Specifications

All auxiliary panels are **read-only by design** (`RO`). shmate never mutates files, kills processes, or auto-executes commands behind the user's back.

### 5.1 Terminal (Primary Pane)
- **Role:** Real interactive login shell (`/bin/bash`, `/bin/zsh`, `$SHELL`) running inside a PTY (`creack/pty` + virtual terminal buffer).
- **Chrome:** Zero internal header or footer bars. Only the shared split divider color and the global footer (`▸ TERM`) indicate focus.
- **Shell CWD Sync:** Polls `/proc/<shell-pid>/cwd` (lightweight `os.Readlink`) on prompt/command idle so the `Files` panel stays synced to the user's current directory automatically (can be pinned/unlinked with `p`).
- **Scrollback** uses `^G [` to browse earlier output and Esc to return. With terminal focus, `Tab`, `Ctrl+C`, `Ctrl+R`, `Ctrl+D`, `Ctrl+L`, arrows, and `vim`/`less`/`htop` pass straight through untouched.

---

### 5.2 Panel `1:FILES` (Read-Only Explorer & Preview)
- **Data Source:** `os.ReadDir` + `os.Lstat` (no recursive walks on open).
- **Header Line:** `▸ 1:FILES  /etc/nginx  4d 9f` (plus `[.]` indicator only when hidden files are shown, or `[/term]` when filter is active).
- **Columns by Density:**
  - `compact`: `name` + `size`
  - `normal`: `name` + `size` + `perm (short 6-char or 9-char)`
  - `expanded`: `name` + `size` + `perm` + `owner` + `mtime`
- **Visual Cues:** Folders appear first in bold bright blue with a leading `▸` (ASCII `>`), a trailing slash and `DIR` in the size column. Keep the slash when clipping names. Use `!` on unreadable entries. Highlight the final component of the current path in cyan.
- **Actions (`RO`):** `↑/↓` or `j/k` move, `Enter` open dir or open read-only preview (capped at `64 KiB`, binary-safe sanitized), `Backspace`/`h` parent dir, `/` live filter, `s` cycle sort (`name/size/mtime`), `.` toggle dotfiles, `c` copy path / paste path into shell prompt (never runs Enter).

---

### 5.3 Panel `2:SYS` (System Information)
- **Data Source:** Pure Linux `/proc` reads (`/proc/stat`, `/proc/meminfo`, `/proc/loadavg`, `/proc/uptime`, `/proc/net/dev`) — zero external binaries spawned.
- **Refresh Cadence:** `2s` ticker while visible; **paused (`0%` CPU)** when collapsed or in Pure Terminal mode.
- **Content by Density:**
  - `compact`: 4 lines — `CPU` bar + %, `RAM` used/total, `DISK /` %, `NET` rx/tx.
  - `normal`: Adds `LOAD` (`1m 5m 15m`), `SWAP`, `UPTIME`, `KERNEL`.
  - `expanded`: Adds per-core CPU bars (up to 8 compact rows) and top-5 CPU/RAM processes (`/proc/[pid]/stat`).
- **Thresholds:** `< 75%` default/accent, `75–89%` `status.warn` (`!`), `>= 90%` `status.err` (`×`).

```text
NORMAL (36c)
  CPU  ▓▓▓░░░░░  24.6%  (4 vCPU)
  LOAD 0.42  0.38  0.31
  RAM  ▓▓░░░░░░  4.2 / 16.0 GiB (26%)
  SWAP ░░░░░░░░  0.0 /  2.0 GiB
  NET  eth0  ↓1.4M/s  ↑420K/s
  UP   42d 11h 18m · Linux 6.8.0
```

---

### 5.4 Panel `3:PORTS` (Listening Sockets)
- **Data Source:** `/proc/net/tcp`, `/proc/net/tcp6`, `/proc/net/udp` (+ `/proc/[pid]/fd` best-effort process attribution when permitted; falls back cleanly to `-` without root).
- **Refresh Cadence:** `3s` while visible, `r` manual refresh; paused when hidden.
- **Columns by Density:**
  - `compact`: `proto:port` + `proc` (e.g. `tcp :443   nginx`)
  - `normal`: `proto` + `bind:port` + `pid/proc`
  - `expanded`: Adds `state` (`LISTEN`/`ESTAB`), `uid`, and exposure badge (`PUBLIC` for `0.0.0.0`/`::` vs `LOCAL` for `127.0.0.1`/`::1`).
- **Visual Cues:** Public binds (`0.0.0.0` / `::`) highlighted with `●` in `status.ok`; loopback-only (`127.0.0.1`) muted (`○`) or `status.warn` for DB ports (`5432`, `3306`, `6379`) when bound publicly.

---

### 5.5 Panel `4:DISK` (Storage & Mounts)
- **Data Source:** `/proc/mounts` (filtered to real filesystems, excluding virtual mounts like `proc`, `sysfs`, `tmpfs` by default) + `syscall.Statfs`.
- **Columns by Density:**
  - `compact`: `mount` + `%` + `used/total`
  - `normal`: `mount` + 8-cell bar + `%` + `used/total` + `fs`
  - `expanded`: Adds `device` (`/dev/nvme0n1p1`), `inodes %`, and on-demand bounded folder-size scan (`Enter` on a mount, depth-limited & cancellable via `Esc`).
- **Safety:** Never runs automatic background `du` scans across `/` (protects remote disk I/O over SSH).

---

### 5.6 Panel `5:CMDS` (Command References)
- **Data Source:** Embedded curated static reference catalog (YAML/JSON compiled into binary) + optional user `~/.config/shmate/commands.yaml`.
- **Strict Safety Guarantee:** **Reference only — NEVER auto-executes.** Optional `i` key inserts the command text into the terminal input buffer *without* trailing newline so the user always reviews and presses `Enter` manually.
- **Categories (Single-Column Flat Filterable List):** `files`, `storage`, `network`, `systemd`, `docker`, `logs`, `processes`, `security`.
- **Views by Density:**
  - `compact`: `command` + 3–4 word summary.
  - `normal`: `command` + concise purpose + risk tag (`RO` vs `!RISK`).
  - `expanded`: Selected command expands inline (or in bottom split in `Layout C`) to show flag-by-flag breakdown + safe example.

```text
NORMAL (42c)
  / filter: sock
▎ ss -tulnp              listening + PIDs
  ss -s                  socket stats
  lsof -i :443           who holds port
  journalctl -u nginx    service logs
  ! rm -rf <path>        [IRREVERSIBLE]
  ─ -t/-u tcp/udp · -l listen · -n numeric
```

---

## 6. Focus, Active Indicators & Keyboard Navigation

### Focus State Machine (Zero Shell Conflicts)
shmate has two input destinations, terminal and visible panel. The prefix, tab picker and quit prompt temporarily capture keys. Canceling restores the previous destination if it is still visible.

1. **`TERM_FOCUS` (Default):** All keystrokes pass directly to the PTY stdin untouched — **except** the configurable prefix key (`Ctrl+G`, abbreviated `^G`). Pressing `^G ^G` sends a literal `0x07` to the shell.
2. **`PREFIX_ARMED` (Panel menu)** opens in the existing footer when Ctrl+G is pressed. Arrow keys move the highlight. Enter opens the highlighted panel, digits 1–5 select directly and Esc cancels. Global shortcuts remain available. The shell retains its size and previous input focus.
3. **`PANEL_FOCUS`:** Ergonomic single-key navigation inside the active auxiliary panel (`j/k`, `/`, `Enter`, `Tab`, `1–5`). Pressing **`Esc`** always returns focus to `TERM_FOCUS` in one keystroke.

---

### Active / Inactive / Collapsed Visual Indicators
Every state is distinguishable with **both** ANSI color and monochrome (`NO_COLOR`) structure:

| State | Shared Divider (`│` / `─`) | Panel Header | Cursor / Row | Bottom Status Bar |
| :--- | :--- | :--- | :--- | :--- |
| **`TERM_FOCUS`** | `border.inactive` (dim) | `[1:FILES]` (selected tab) | Shell cursor follows the active program | `▸ TERM` (`accent.primary`, Bold) |
| **`PANEL_FOCUS`** | `border.active` (cyan / bold) | `▸ 1:FILES` (`accent.primary`, Bold) | Hide shell cursor and use `▎` + `bg.select` on row | `▸ FILES` (`accent.primary`, Bold) |
| **`PREFIX_ARMED`** | Unchanged | Unchanged | Unchanged | `Ctrl+G  Panels` with the selection in brackets and reverse video |
| **Collapsed Split** | Removed (`0` cells) | Removed (`0` rows) | Full terminal width | `▸ TERM` and a Ctrl+G menu hint |

---

### Global Keybindings (Prefix `^G` — Configurable)
| Chord | Action | Notes |
| :--- | :--- | :--- |
| `^G v` | Select **Layout A** (Right Vertical Split) | Show the right split and retain keyboard focus |
| `^G h` | Select **Layout B** (Bottom Horizontal Split) | Show the bottom drawer and retain keyboard focus |
| `^G s` | Toggle **Layout C** (Dual Stacked Split) | Splits right dock into Top + Bottom (requires `>= 120 cols`) |
| `^G 1`..`5` | Open or select panel tab (`1:FILES`, `2:SYS`, `3:PORTS`, `4:DISK`, `5:CMDS`) | Reveal the split and retain keyboard focus |
| `^G +` (or `a`) | Quick inline tab picker (`[1]files [2]sys [3]ports [4]disk [5]cmds`) | Lets user add any panel tab without memorizing numbers |
| `^G Tab` | Toggle focus between Terminal and active split | Works seamlessly from both sides |
| `^G x` | Close active panel tab (auto-collapses split when last tab closes) | `Last tab closed → Pure Terminal` automatically |
| `^G z` | Toggle **Zen Mode** (Pure Terminal `100%`) | Remembers previous split layout for instant restore |
| `^G d` | Cycle panel density (`compact` → `normal` → `expanded`) | Overrides auto-density for current session |
| `^G [` | Browse terminal scrollback | Use arrows or j/k for lines, Page Up/Down for pages and Esc to return |
| `^G r` | Refresh Files and Disk | Only visible panels request data |
| `^G ^G` | Pass literal `Ctrl+G` to terminal | Standard prefix escape |
| `^G q` | Quit shmate (inline `[y/N]` prompt in bottom bar) | Only `y` or `Y` exits. Enter, Esc and other keys cancel. |

### Panel-Scoped Keybindings (Active Only in `PANEL_FOCUS`)
| Key | Scope | Action |
| :--- | :--- | :--- |
| `Esc` | All panels | Return focus immediately to `TERM_FOCUS` |
| `Tab` | All panels | Cycle tabs in A/B. Switch between visible panes in C. |
| `[` / `]` | All panels | Previous / next tab in the current pane. Shift+Tab also selects the previous tab. |
| `+` (or `a`) | All panels | Add another panel as a new tab inside the current split |
| `x` | All panels | Close current tab (collapses split to Pure Terminal if last tab) |
| `1`..`5` | All panels | Open/add or jump directly to that panel tab |
| `↑/↓` or `j/k` | Lists / tables | Move selection row |
| `g` / `G` | Lists / tables | Jump to top / bottom |
| `Enter` | `FILES` / `DISK` / `CMDS` | Open dir or RO preview (`FILES`), bounded scan (`DISK`), expand detail (`CMDS`) |
| `Backspace` / `h` | `FILES` | Parent directory (or close RO preview) |
| `/` | `FILES` / `PORTS` / `CMDS` | Inline 1-line live filter (`Esc` clears) |
| `s` | `FILES` / `PORTS` | Cycle sort column |
| `.` | `FILES` | Toggle hidden dotfiles |
| `p` | `FILES` | Pin/unpin directory from shell CWD sync |
| `c` / `i` | `FILES` / `CMDS` | Insert selected path (`c`) or command (`i`) into shell prompt **without Enter** |
| `r` | `SYS` / `PORTS` / `DISK` | Manual immediate refresh |

### Bottom Bar Shortcut Hint Rule
- Use one row of text with a thin frame and vertical separators for the focus, shortcuts and optional layout details. Keep the frame outside the shell grid.
- Keep the default footer to a menu hint and two common actions. In the panel menu, place navigation on the top rule, the five options on the center row and layout shortcuts on the bottom rule. Preserve these three rows throughout navigation.

---

## 7. Bubble Tea / Lip Gloss Implementation Notes

### Core Go Package & Library Map
| Responsibility | Recommended Go Package | Notes |
| :--- | :--- | :--- |
| TUI Event Loop & Elm Architecture | `charm.land/bubbletea/v2` | Set `tea.View.AltScreen` and mirror the emulator cursor via `tea.View.Cursor` |
| Layout Composition & ANSI Styling | `charm.land/lipgloss/v2` | Respects `NO_COLOR`, auto-detects color profile (`Ascii`, `ANSI`, `ANSI256`, `TrueColor`) |
| Reusable Inputs / Viewports | `charm.land/bubbles/v2` (`viewport`, `textinput`) | Use for 64 KiB file preview scrolling and `/` inline filter input |
| Interactive shell PTY | `github.com/creack/pty` | Spawns `$SHELL` with proper `TERM=xterm-256color` and synced `pty.Winsize` |
| Terminal Emulation Cell Buffer | `charm.land/cvt` | Translates PTY ANSI streams into a fixed `(w × h)` grid safe to compose in `View()` |

### Root `tea.Model` Structure
```go
type LayoutMode int // LayoutPure, LayoutRight, LayoutBottom, LayoutDual
type FocusMode  int // FocusTerm, FocusPrefix, FocusPanel
type Density    int // DensityAuto, DensityCompact, DensityNormal, DensityExpanded

type SplitPane struct {
    tabs      []PanelKind // dynamically appended as user opens panels (empty = hidden)
    activeIdx int
}

type AppModel struct {
    width, height int
    layout        LayoutMode
    prevLayout    LayoutMode // restored on ^G z exit
    focus         FocusMode
    activePane    PaneID     // PanePrimarySplit | PaneSecondarySplit
    density       Density

    primarySplit   SplitPane // Right split (A/C) or Bottom drawer (B)
    secondarySplit SplitPane // Optional stacked bottom split in Layout C

    term   TermModel   // PTY + VT cell grid (always fixed dominant pane)
    files  FilesModel  // 1:FILES
    sys    SysModel    // 2:SYS
    ports  PortsModel  // 3:PORTS
    disk   DiskModel   // 4:DISK
    cmds   CmdsModel   // 5:CMDS
}
```

### Deterministic Cell Layout & Resize (`tea.WindowSizeMsg`)
1. **Reserve the footer** with `bodyH = height - status.H`. Its height is 3 at 80×24 or larger and 1 in narrow mode.
2. **Compute exact pane rectangles** (`computeRects(width, bodyH, layout)`):
   - Always subtract `1` column for a vertical hairline `│` or `1` row for a horizontal hairline `─` so `sum(widths) + dividers == width` (zero wrapping overflow!).
   - Enforce the **Hard Terminal Floor (`>= 60%` area, `>= 50×12`)**: if `width < 80 || height < 24`, force `LayoutPure`. If `LayoutDual` violates the floor, demote to `LayoutRight`.
3. **Sync PTY Size:** Call `pty.Setsize(ptmx, &pty.Winsize{Cols: uint16(termRect.W), Rows: uint16(termRect.H)})` whenever `termRect` changes (debounce ~`30–50ms` during rapid window drag).
4. **Hard Clipping in `View()`:** Every pane render passes through `lipgloss.NewStyle().Width(r.W).Height(r.H).MaxWidth(r.W).MaxHeight(r.H)` before `lipgloss.JoinHorizontal` / `lipgloss.JoinVertical` so a stray long filename or log line can never corrupt the split alignment.

### SSH Performance & Resource Rules
- **Pause Hidden Tickers:** `SysModel` (`2s`) and `PortsModel` (`3s`) only emit `tea.Tick` commands while actually visible in an open split. In Pure Terminal mode, shmate's idle CPU overhead is effectively `0%`.
- **Single-Pass Frame Render:** Compose panes using shared 1-cell divider strings (`strings.Repeat("│\n", bodyH)`) — never wrap panes in 4-sided `lipgloss.NormalBorder()` boxes.
- **Locale / ASCII Fallback:** Detect UTF-8 support (`LC_ALL`/`LANG`); if non-UTF-8, swap box-drawing glyphs (`│`, `─`, `├`, `▸`, `▎`, `▓`, `░`) to pure ASCII (`|`, `-`, `+`, `>`, `|`, `#`, `-`) via a single `GlyphSet` struct.

---

## 8. Visual References
- [Layout A · right split](docs/references/layout-a-right-split.png) illustrates the shared divider, compact rows, ANSI accents and reversed selection. Use the dynamic tab rules in section 3, even though the reference shows every tab open. Use the framed footer from section 6.
