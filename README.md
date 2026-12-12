# SMate

SMate opens your interactive login shell with optional side panels. It runs on macOS and targets Linux over SSH. Commands run on the machine where you start SMate, with your normal permissions.

## Run locally

Use Go 1.27.3 or newer, Make and an interactive terminal.

```sh
make run
```

Type `pwd` and press Enter. SMate starts `$SHELL` in a pseudo-terminal, falling back to `/bin/sh` if the variable is empty. Your shell handles editing, history, completion and interrupts. Use `exit` or Ctrl+D at an empty prompt to leave.

Running `make run` or `smate` inside SMate prints a reminder and keeps the current session open. To restart, type `exit` first. For a second session, open another terminal tab.

Press **Ctrl+G** using Control (⌃ on Mac), then release both keys. When the bottom bar shows **Next key**, press **1** to open Files or **Esc** to cancel. In the shell, type `cd internal/app` and press Enter. Files follows the shell directory and you can keep typing. Press **Ctrl+G Tab** to navigate the panel and **Esc** to return to the shell.

## Shortcuts

| Keys | Action |
| --- | --- |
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

- **Files** lists up to 256 directory entries with folders first. It reads metadata only. An expanded row shows the numeric owner ID. The `256+` marker indicates a partial listing.
- **Sys** shows the host, OS, architecture, logical CPU count, shell, process ID and terminal size.
- **Ports** shows example data marked `DEMO`.
- **Disk** shows usage for the filesystem containing the shell directory.
- **Cmds** is a static reference. Selecting a command never runs it.

Files and Disk look up the shell directory through `/usr/sbin/lsof` on macOS or `/proc/<pid>/cwd` on Linux. They refresh when opened and shortly after Enter in the shell. After a long-running command, use `Ctrl+G r` to refresh again. An SSH command inside a local shell leaves these panels attached to the local machine. Start SMate on the remote host for remote data.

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
