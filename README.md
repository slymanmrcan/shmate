# SMate

SMate opens your interactive login shell with optional side panels. It runs on macOS and targets Linux over SSH. Commands run on the machine where you start SMate, with your normal permissions.

## Run locally

Use Go 1.27.3 or newer, Make and an interactive terminal.

```sh
make run
```

Type `pwd` and press Enter. SMate starts `$SHELL` in a pseudo-terminal, falling back to `/bin/sh` if the variable is empty. Your shell handles editing, history, completion and interrupts. Use `exit` or Ctrl+D at an empty prompt to leave.

Running `make run` or `smate` inside SMate prints a reminder and keeps the current session open. To restart, type `exit` first. For a second session, open another terminal tab.

Press **Ctrl+G** using Control (⌃ on Mac), then release both keys. Choose a panel with **Left/Right** and press **Enter**. **Esc** cancels. On a fresh session, Files is already highlighted. In the shell, type `cd internal/app` and press Enter. Files follows the shell directory and you can keep typing. Press **Ctrl+G Tab** to navigate the panel and **Esc** to return to the shell.

## Shortcuts

| Keys | Action |
| --- | --- |
| `Ctrl+G`, arrows, Enter | Pick a panel in the footer. The menu keeps the current shell size. |
| `Ctrl+G 1` through `5` | Show Files, Sys, Ports, Disk or Cmds. Keep the current keyboard focus. |
| `Ctrl+G v`, `h` or `s` | Use a right pane, bottom drawer or two stacked panes. The last layout needs 120 columns. |
| `Ctrl+G Tab` | Switch between terminal and panel input. The footer identifies the active input. |
| `Ctrl+G z` | Hide or restore the panels. |
| `Ctrl+G x`, `+` or `d` | Close the active tab, pick a tab or cycle density. |
| `Ctrl+G r` | Refresh visible Files and Disk data. |
| `Ctrl+G [` | Read earlier terminal output. Use arrows, j/k or Page Up/Down, then Esc to return. |
| `Ctrl+G Ctrl+G` | Send Ctrl+G to the shell. |
| `Ctrl+G q` then `y` | Close SMate and its shell. Enter or Esc cancels. |

With a panel focused, use `1`–`5` or `+` to add tabs, `[` and `]` to switch tabs, and `x` to close one. Tab cycles tabs in a single pane or switches panes in a double split. Navigate lists with `j/k`, arrows or `g/G`. Below 80×24 cells, panels hide and input returns to the terminal. Enlarging the window restores the tabs.

## Current panels

- **Files** lists up to 256 directory entries with folders first. Folders have a leading arrow, a trailing slash and a `DIR` label. Files show their size. Panes under 44 columns default to compact file rows. Use `Ctrl+G d` to cycle through permissions and numeric owner IDs when space permits. The `256+` marker indicates a partial listing.
- **Sys** shows the host, OS, architecture, logical CPU count, color profile, shell, process ID and terminal size.
- **Ports** shows example data marked `DEMO`.
- **Disk** shows usage for the filesystem containing the shell directory.
- **Cmds** is a static reference. Selecting a command never runs it.

Files and Disk look up the shell directory through `/usr/sbin/lsof` on macOS or `/proc/<pid>/cwd` on Linux. They refresh when opened and shortly after Enter in the shell. After a long-running command, use `Ctrl+G r` to refresh again. An SSH command inside a local shell leaves these panels attached to the local machine. Start SMate on the remote host for remote data.

## Terminal colors

Press `Ctrl+G`, then `2`. The **COLORS** row shows the outer terminal profile detected by SMate. On a color terminal the five dots sample the palette used for folders (bright blue), shortcuts (cyan), healthy status (green), warnings (yellow) and errors (red). The terminal theme controls the exact shades. The interface uses the same 16-color palette on ANSI 16, ANSI 256 and TrueColor profiles.

If the profile is **Monochrome**, check these values in the SSH shell **before starting SMate**. The shell inside SMate has its own `TERM=xterm-256color`.

```sh
printf 'TERM=%s  NO_COLOR=%s\n' "$TERM" "${NO_COLOR-}"
tput colors
```

`NO_COLOR=1` requests a monochrome interface. If that was unintentional, try `env -u NO_COLOR ./bin/smate` for one session. A missing or dumb `TERM` can also disable colors. Use an interactive SSH terminal with a terminal type that matches your client.

## Verify and build

```sh
make test
go vet ./...
make build          # bin/smate
make build-linux    # bin/smate-linux-amd64 and bin/smate-linux-arm64
```

Cross-compilation checks the build. Use the [acceptance checks](docs/ROADMAP.md) to track Linux runtime and SSH testing separately.

## Project guides

- [Product brief](docs/BRIEF.md) defines scope and constraints.
- [Design specification](DESIGN.md) describes the target layouts, key bindings and panel behavior.
- [Roadmap](docs/ROADMAP.md) separates working features from planned work and lists checks for each stage.
