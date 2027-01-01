# shmate — TUI Design Specification

> **Scope** · Target behavior for shmate. See the [runnable features](README.md) and [implementation roadmap](docs/ROADMAP.md) for current status.\
> **Target Stack:** Go (`Bubble Tea` + `Lip Gloss`)  
> **Environment:** Linux terminal over SSH (monospace character grid)

---

## 1. Design Principles & Guardrails

### Core Tenets
1. **Shell First:** The real interactive terminal is always the primary anchor. Panels assist the shell and never crowd it out.
2. **Monospace Grid Honesty:** Every element aligns strictly to integer character cells (`cols × rows`). No fractional spacing, no fake shadows, no simulated GUI cards.
3. **Minimal Chrome:** Use whitespace, 1-cell shared hairlines (`│`, `─`), and text attributes (`Bold`, `Faint`, `Reverse`) instead of 4-sided boxes around every widget. Never nest borders.
4. **Zero-Friction Pass-Through:** Keystrokes go directly to the terminal when it has focus. Switching to or toggling panels uses explicit shortcuts (detailed in Section 6).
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
| **Baseline (Minimum)** | `80×24` | All four regions fit. The terminal has 53 columns and 13 rows. |
| **Standard (Target)** | `120×36` | The 84×24 terminal has a drawer below and two stacked panels at right. |
| **Wide** | `>= 160×45` | Wider panels allow more file metadata. |

---

## 2. Visual System (ANSI & Lip Gloss Tokens)

### Color Strategy
- **Baseline:** 16-color ANSI palette (`0–15`) with `lipgloss.NoColor{}` on default surfaces so shmate inherits the user's SSH terminal theme seamlessly.
- **ANSI 256 and TrueColor** use the dark palette until the terminal reports a light background. ANSI 256 uses the nearest indexed colors. The shell and panel backgrounds stay transparent.
- Open panels share their heading color with their underlined footer entry. Files uses blue, System purple, Ports green, Disk cyan and Commands amber.
- **`NO_COLOR` / Monochrome Rule:** Every semantic state (active pane, selected row, warning, error) must also have a structural or attribute cue (`▸`, `▎`, `Bold`, `Reverse`, `!`).

### Semantic Color Tokens
| Token | 16-Color ANSI | TrueColor (light / dark) | `NO_COLOR` Fallback | Usage |
| :--- | :--- | :--- | :--- | :--- |
| `bg.terminal` | `NoColor` (inherit) | `NoColor` (inherit) | `NoColor` | Main terminal & panel canvas |
| `bg.select` | Reverse accent | Reverse accent | `Reverse(true)` | Selected list row / active item |
| `fg.primary` | `NoColor` (inherit) | `NoColor` (inherit) | Default | Primary text & values |
| `fg.muted` | ANSI `8` | `#596779` / `#94A3B8` | Default | Metadata and descriptions |
| `fg.label` | ANSI `5` | `#793BB7` / `#C4A1FF` | Uppercase | System fields |
| `border.inactive` | ANSI `8` | `#8D9EB5` / `#506480` | Visible rule | Shared hairline divider |
| `border.active` | ANSI `6` | `#00767D` / `#5FD7D7` | Focus marker in heading | Active panel divider |
| `accent.primary` | ANSI `6` | `#00767D` / `#5FD7D7` | Bold keys | Shortcuts and selections |
| `status.ok` | ANSI `2` | `#10734C` / `#62D6A1` | Protocol or percentage | Listening ports, low disk usage |
| `status.warn` | ANSI `3` | `#965600` / `#FFC56B` | Percentage or warning text | Disk usage from 75% to 89%, caution states |
| `status.err` | ANSI `1` | `#B4213C` / `#FF7889` | Percentage or `!` | Disk usage at 90% or more, risky commands and errors |
| `status.info` | ANSI `12` | `#195DB7` / `#69B4FF` | Arrow and `DIR` | Folders |

### Monospace Text Hierarchy
- **Panel header** uses one line for the title, read-only indicator and close button, e.g. `▸ FILES    RO  [×]`. With mouse controls disabled, show the menu shortcut in place of the button.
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

## 3. Four-pane layout

Start every session with the shell focused. Read the optional [startup layout](README.md#startup-layout) once before sizing the shell. By default, Files and System occupy the right column. Ports opens below the terminal on both Linux and macOS. Each region shows one panel. Ports, Disk and Commands replace each other directly, with no hidden stack.

```text
                                              │ FILES                   RO  [×]
  user@server ~$                              │ /etc/nginx
                                              │   ▸ conf.d/                DIR
                                              │     nginx.conf            2.4K
                                              ├──────────────────────────────
                                              │ SYS ────────────── ● 2s RO [×]
                                              │ CPU              24%  8 logical
────── CPU  24% ── RAM  34% ── DISK  43% ─────┤ RAM           34%  2.7G / 8.0G
 [PORTS  5]  Disk  Commands ─── ● 3s  RO  [×] │ HOST                    server
   TYPE  PID / PROCESS    SCOPE       ADDRESS │ OS               linux / amd64
   tcp   842/sshd         ANY      0.0.0.0:22 │
```

Closing either right panel expands its neighbor. Closing both widens the shell and drawer. Closing the drawer expands the shell vertically. Each divider occupies exactly one cell and disappears with its panel. `^G z` hides or restores the open set. Closing the final panel leaves the full terminal and footer. Use `^G 0` to restore the session’s startup layout.

The drawer divider reuses the visible System and directory snapshots. It adds bars when the drawer is at least 68 columns wide. System keeps up to eight CPU and RAM samples while visible. Clicking an inactive drawer tab switches its content and preserves shell focus. Clicking the active title focuses the drawer.

| Preset | Shortcut | Panels |
| --- | --- | --- |
| Startup | `^G 0` | Configured panels or the four-pane default |
| A | `^G v` | Files at right |
| B | `^G h` | Current or default drawer at full width |
| C | `^G s` | Files above System at right |

| Window | Terminal | Files | System | Drawer |
| --- | --- | --- | --- | --- |
| 80×24 | 53×13 | 26×10 | 26×10 | 53×7 |
| 120×36 | 84×24 | 35×16 | 35×16 | 84×8 |
| 160×45 | 112×30 | 47×20 | 47×21 | 112×11 |

Below 80 columns or 24 rows, hide all panels, reduce the footer to one row and return focus to the terminal. Restore only the open panels when space permits. Resizing never moves input from the shell to a panel.

---

## 4. View Density States (`compact` / `normal` / `expanded`)

Cycle `auto → compact → normal → expanded → auto` with `^G d`. Automatic density uses the full pane width including padding. The bottom drawer defaults to compact regardless of width. Files also uses compact rows in panes narrower than 44 columns. A manual choice takes precedence in every layout.

| Density | Trigger / Target Width | Goal | Chrome & Columns |
| :--- | :--- | :--- | :--- |
| **`compact`** | `< 34 cols` or bottom drawer | Single-line rows | Files shows names and sizes. Ports shows column headings unless a partial-list warning occupies that row. |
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

- **Browsing:** Opening a folder never moves the shell. `[browse]` marks the path. Esc or a directory change in the shell returns Files to the shell directory. Read-only modes stay in the startup directory.

---

### 5.3 Panel `2:SYS` (System Information)
- Linux reads `/proc` directly. macOS estimates RAM usage from physical memory, free pages and file-backed pages via `sysctl`.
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
- Linux reads the TCP and UDP socket tables under `/proc/net`. macOS reads numeric socket fields from `/usr/sbin/lsof` with a two-second timeout. Both platforms limit the list to 256 rows.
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
  - `expanded`: Selected command expands inline (or in the drawer) to show flag-by-flag breakdown + safe example.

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

### Focus and shortcuts

Interactive sessions start with shell focus. In `--safe` and `--production` the overview replaces the shell for the entire session. Production also keeps a red PROD label in the footer. The footer shows the configured menu and exit keys. The table lists defaults. A focused panel has an accent divider and a `▸` title marker. Its selected row uses reverse video and a `▎` marker. The shell cursor is visible only when the shell owns input and the running program requests a cursor.

| After Ctrl+G | Action |
| --- | --- |
| 1–5 | Toggle Files, System, Ports, Disk or Commands. Preserve shell focus. |
| Tab | Switch between terminal and panel input. |
| z | Hide or restore open panels. |
| Arrow keys, Enter | Highlight a panel and apply the displayed Open or Close action. Esc cancels. |
| 0, v, h, s | Apply the corresponding layout from section 3. |
| x | Close the active visible panel. |
| d | Cycle detail level. |
| r | Refresh visible panels. |
| [ | Browse terminal history with arrows, j/k and Page Up/Down. `/` searches the scrollback and the live screen. Esc returns. |
| c | Copy only the currently visible shell screen (via OSC 52 where supported) and display just those rows on the alternate screen without panels or scrollback. Esc returns. |
| Ctrl+G | Pass a literal Ctrl+G to the shell. |
| q | Request exit. Y confirms and Esc or Enter cancels by default. Setting `confirm_quit` to false skips the prompt. |

Ctrl+Q requests exit at the shell prompt unless the quit key is remapped or Ctrl+Q is the menu key. Press Ctrl+G then Ctrl+Q to send a literal Ctrl+Q to the shell. Clicking Quit uses the same confirmation setting. The confirmation buttons appear on a different row so double-clicking Quit cannot confirm it.

With terminal focus, a separate foreground process group or an alternate screen gives the inner program priority over direct shortcuts. Ctrl+Q and distinct Ctrl+digits go to that program. Only the configured menu key remains reserved. Press it twice to send it literally. The footer switches back to menu bindings until the shell regains control.

With terminal focus, function keys, Tab and ordinary text go to the shell. With panel focus, Tab and Shift+Tab move between visible panels, 1–5 select a panel, x closes it, r refreshes visible data and q exits shmate. Esc or Ctrl+C returns to the terminal. Use arrows or j/k in lists and g/G to jump to the ends. Closing a focused panel moves focus to the next visible one, or to the terminal if none remain.

In terminal focus the footer lists all five panels, underlines open panels and shows Hide or Restore, Reset and Menu. When the terminal reports key disambiguation or sends a distinct Ctrl+digit event, show direct bindings for the panels (Ctrl+1–5), Hide (Ctrl+9) and Reset (Ctrl+0). Otherwise show the menu bindings. Never infer a modifier from a digit or a legacy control byte.

By default the terminal handles mouse selection in the shell, history and login notice. Press Ctrl+G to enable panel clicks. Click a footer item to activate it, a panel title to focus it, its `[×]` button to close it, or the terminal to resume typing. ASCII mode uses `[x]`. An explicit `mouse` setting enables or disables reporting across the dashboard. Narrow mode and plain output always leave selection to the terminal.

The Ctrl+G menu uses the existing three footer rows. The top shows navigation and the selected action, the middle lists clickable panels and the bottom shows shortcuts. Neither entering nor canceling the menu resizes the shell.

### Planned panel actions

| Key | Scope | Action |
| --- | --- | --- |
| `Enter` | `DISK` / `CMDS` | Bounded scan (`DISK`), expand detail (`CMDS`) |
| `/` | `FILES` / `PORTS` / `CMDS` | Inline 1-line live filter (`Esc` clears) |
| `s` | `FILES` / `PORTS` | Cycle sort column |
| `.` | `FILES` | Toggle hidden dotfiles |
| `p` | `FILES` | Pin/unpin directory from shell CWD sync |
| `c` / `i` | `FILES` / `CMDS` | Insert selected path (`c`) or command (`i`) into shell prompt **without Enter** |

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

### Panel state

The model records whether Files and System are open, the panel occupying the drawer, the active panel and keyboard focus. The drawer uses zero for a closed panel. Hiding panels or shrinking the window preserves these choices. Startup requests an asynchronous snapshot of visible data alongside the first shell read.

### Deterministic Cell Layout & Resize (`tea.WindowSizeMsg`)
1. **Reserve the footer** with `bodyH = height - status.H`. Its height is 3 at 80×24 or larger and 1 in narrow mode.
2. **Compute exact pane rectangles** (`ComputeLayout(width, height, files, system, bottom)`):
   - Always subtract `1` column for a vertical hairline `│` or `1` row for a horizontal hairline `─` so `sum(widths) + dividers == width` (zero wrapping overflow!).
   - Keep at least 60% of the body width and 60% of its height for the shell, with a minimum of 50×12 cells when panels are visible.
3. **Sync PTY Size:** Call `pty.Setsize(ptmx, &pty.Winsize{Cols: uint16(termRect.W), Rows: uint16(termRect.H)})` whenever `termRect` changes (debounce ~`30–50ms` during rapid window drag).
4. **Hard Clipping in `View()`:** Every pane render passes through `lipgloss.NewStyle().Width(r.W).Height(r.H).MaxWidth(r.W).MaxHeight(r.H)` before `lipgloss.JoinHorizontal` / `lipgloss.JoinVertical` so a stray long filename or log line can never corrupt the split alignment.

### SSH Performance & Resource Rules
- **Pause Hidden Tickers:** `SysModel` (`2s`) and `PortsModel` (`3s`) only emit `tea.Tick` commands while actually visible in an open split. In Pure Terminal mode, shmate's idle CPU overhead is effectively `0%`.
- **Single-Pass Frame Render:** Compose panes using shared 1-cell divider strings (`strings.Repeat("│\n", bodyH)`) — never wrap panes in 4-sided `lipgloss.NormalBorder()` boxes.
- **Locale / ASCII Fallback:** Detect UTF-8 support (`LC_ALL`/`LANG`); if non-UTF-8, swap box-drawing glyphs (`│`, `─`, `├`, `▸`, `▎`, `▓`, `░`) to pure ASCII (`|`, `-`, `+`, `>`, `|`, `#`, `-`) via a single `GlyphSet` struct.

---

## 8. Visual References
- [Layout A · right split](docs/references/layout-a-right-split.png) illustrates the shared divider, compact rows, ANSI accents and reversed selection. Use the layout in section 3 and the shortcuts in section 6 for the current interface.
