# shmate implementation roadmap

The [design specification](../DESIGN.md) describes the target product. The [quick start](../README.md) covers the current build. Complete each step with its checks before marking it done.

| Step | Status | Deliverable | Acceptance checks |
| --- | --- | --- | --- |
| 0 | Done | Scope and design | The [brief](BRIEF.md) and [four-pane layout](../DESIGN.md) define the default experience. The [right split reference](references/layout-a-right-split.png) illustrates visual styling. |
| 1 | Done | Interactive UI preview | Pass the keyboard and size checks below with sample data. Run unit tests, vet and native and Linux builds. |
| 2 | Implemented locally | Interactive terminal | Validate shell input, scrollback, full-screen apps, resizing and exit on macOS. Linux runtime checks remain in step 6. |
| 3 | In progress | Read-only Files | The first 256 entries follow the shell directory. Add pinning, browsing, sorting, filtering and a sanitized 64 KiB preview. Verify empty directories, denied access, symlinks and binary files. |
| 4 | In progress | Live Sys, Ports and Disk | Host, shell and filesystem details are available. Linux adds on-demand load, memory, uptime and TCP/UDP snapshots. Add visible-only timed updates, process attribution where permitted and mount enumeration. Test restricted process data and missing files. Refresh only visible panels, stop polling in Zen and keep disk scans explicit and cancellable. |
| 5 | Planned | Command references | Load a searchable catalog with risk labels and flag details. Insert reviewed text only on explicit request. Test that insertion cannot submit a line or execute a command. |
| 6 | In progress | Linux and SSH validation | Run the keyboard and terminal checks on Linux over SSH. Verify terminal restoration, resize, low idle activity, ASCII and monochrome display. Record the architecture and runtime actually tested. |

## Step 1 · Keyboard and size checks

Verified on macOS arm64 with Go 1.27.3. Unit tests, `go vet ./...`, `go test -race ./...`, module verification and native build passed. Local tmux sessions exercised the preview in color, monochrome and ASCII modes. Both Linux targets cross-compiled. See step 6 for current Linux and SSH coverage.

Use the default configuration for these checks and start with `make run`. Each `^G` means Ctrl+G followed by one key.

| Check | Expected result |
| --- | --- |
| Start at 120×36 and run `pwd` | Input goes to the 84×24 shell. Files and System share the right side. Linux shows Ports underneath the shell and macOS shows Disk. |
| Press `^G 1`, `^G 2`, then `^G 1` again | System fills the right side, the left column widens, then Files alone returns at right. |
| Press `^G 5`, `^G 4` and `^G 4` again | Commands and Disk each replace the drawer. Closing Disk gives its space back to the terminal. |
| Press `^G z` twice | Only Files returns. A closed panel stays closed. |
| Press `^G 0`, `^G Tab`, Tab, Shift+Tab and Esc | Restore all panes, enter Files, move to System, return to Files, then return to the shell. |
| Press `^G`, Right, then Enter | The menu offers to close System. Enter applies the change and keeps shell focus. |
| Press `^G Tab`, then 5 and G | Commands focuses the last entry. Its risk marker remains visible. |
| Shrink to 80×24, then 79×24 and expand to 160×45 | Four regions fit at the minimum size. A smaller window hides panels. Enlarging preserves closed panels and the shell keeps focus. |
| Type `echo query` and press Enter. Press `^G q`, then Esc. Repeat in a panel with q then Y. | The shell receives the entire word. Canceling restores focus. Y closes the session. |
| Set `confirm_quit` to false and restart. Press `^G q`. | The menu shortcut exits immediately. |
| Launch `--safe` and `--production` with a missing shell path. Try typing, pasting, refreshing, switching panels and resizing. | No shell starts. Files shows the startup directory. Production keeps its PROD label through menus, resizing and confirmation. |
| Try a custom menu key and remap Files and Quit. | The menu shows the new keys. Pressing the new menu key twice passes it to the shell. |
| On a terminal with distinct Ctrl+digit events, press Ctrl+1, Ctrl+9 twice and Ctrl+0. | Files stays closed after restoring the panels. Reset brings it back. Plain digits still reach the shell. |
| Click a panel name, its heading, its close button and Reset. Repeat with `mouse` disabled. | Clicks toggle, focus, close and reset panels. Disabling the mouse restores the keyboard hints and leaves clicks to the terminal. |

Repeat with `NO_COLOR=1 make run` and `LC_ALL=C make run`. Check that headings, the selected row and warnings remain distinguishable. At 80×24 and above, check that a thin frame surrounds one shortcut row. Below that size the footer uses one unframed row. Press Ctrl+G to see the five panels. Check that the arrow keys only move the highlight and Esc cancels. Verify the folder arrow, slash and DIR label with colors disabled.

## Step 2 · Terminal checks

In terminal focus the function keys, Enter, `q` and Ctrl+C go to the shell. Opening a panel or changing the layout preserves input focus.

Local checks on macOS arm64 with zsh covered Unicode input, Ctrl+C, Ctrl+D, a partial command across a layout change, scrollback, `stty size`, `less`, `vim`, window resizing and exit. A separate test used redirected stdin and an interactive controlling terminal.

- Compare `stty size` with the terminal rectangle before and after opening, resizing, hiding and closing panels.
- Check typing, Unicode, paste, Tab completion, arrows, Ctrl+R, Ctrl+C, Ctrl+L and literal `^G ^G`. Panel shortcuts must never leak into the shell.
- Run `less` and `vim` on a test file. Check cursor movement, alternate screen restoration and redraw after resizing.
- Check shell EOF, shell startup failure and confirmed application exit. The parent terminal must recover its cursor and input mode and the child process must be reaped.


## Steps 3 and 4 · Current panel checks

- Start a new session at 120×36. Files and Sys show the local directory and shell details.
- Run `cd internal/app` from the project root. Compare Files with `ls -a`. Verify that changing focus or the layout keeps the same shell PID.
- If Disk is closed, open it with `^G 4`. Compare the current filesystem totals with `df -h .`. Use `^G r` to refresh.
- On Linux, compare Sys with `/proc/loadavg`, `/proc/meminfo` and `/proc/uptime`. Refresh with `^G r`. Verify that values reflect the current namespace and host configuration.
- Compare Ports with `ss -lntu` in the same Linux network namespace. Check the partial and unavailable states with fixtures. On macOS, check the Linux requirement message.
- Confirm that Cmds is labeled as a reference and that Enter with panel focus never sends a command to the PTY.

## Step 6 · Linux and SSH coverage

An unprivileged, network-isolated Linux ARM64 container with Go 1.27.5 passed the unit and race tests, including actual PTY input, resize and exit, and a temporary TCP loopback listener. The Linux AMD64 app tests also passed under emulation. Both Linux archives were unpacked and exercised in a 120×36 PTY using `/bin/sh`. Checks covered all five panels, directory changes, shell input and exit. A container test does not cover the SSH transport.

Still to verify on a disposable Linux host over SSH with a normal user account:

- Record the OS, CPU architecture, shell, terminal type and client. Repeat the step 2 terminal checks over SSH.
- Resize below 80×24 and restore, then exercise a full-screen program and return to the prompt.
- Compare panel data with the same account and namespace. Check idle activity with panels visible and hidden.
- Exit normally and confirm the outer terminal recovers. Test disconnection in a separate session with no important work running.
