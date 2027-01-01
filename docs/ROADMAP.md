# shmate implementation roadmap

The [design specification](../DESIGN.md) describes the target product. The [quick start](../README.md) covers the current build. Complete each step with its checks before marking it done.

| Step | Status | Deliverable | Acceptance checks |
| --- | --- | --- | --- |
| 0 | Done | Scope and design | The [brief](BRIEF.md) and [four-pane layout](../DESIGN.md) define the default experience. The [right split reference](references/layout-a-right-split.png) illustrates visual styling. |
| 1 | Done | Interactive UI preview | Pass the keyboard and size checks below with sample data. Run unit tests, vet and native and Linux builds. |
| 2 | Done | Interactive terminal | Shell input, scrollback, full-screen apps, resizing and exit tested on macOS and over SSH on Linux. |
| 3 | In progress | Read-only Files | The first 256 entries follow the shell directory, including delayed changes. Supports live `/` filtering, `.` dotfile toggling, `c` path copying, safe shell-quoted `i` path insertion (never submits), and sanitized 64 KiB text previews in interactive sessions. Enter opens folders and `h` goes up while the shell stays in place. Pinning and sorting remain open. |
| 4 | In progress | Live Sys, Ports and Disk | Visible System and Ports panels refresh every 2 and 3 seconds respectively. Both platforms show CPU, RAM, visible socket owners, and mounted filesystems in Disk (with `c` mount copy). Linux adds load and uptime. On-demand cancellable disk folder scans remain open. |
| 5 | In progress | Command references | Built-in searchable `/` catalog with categories, risk labels and `c` clipboard copy without ever submitting to the shell. Flag details and custom YAML catalog remain open. |
| 6 | Verified on Linux ARM64 | Linux and SSH validation | OpenSSH over loopback in disposable Debian, including terminal restoration and resizing. See the coverage and limits below. |

## Step 1 · Keyboard and size checks

Verified on macOS arm64 with Go 1.27.3. Unit tests, `go vet ./...`, `go test -race ./...`, module verification and native build passed. Local tmux sessions exercised the preview in color, monochrome and ASCII modes. Both Linux targets cross-compiled. See step 6 for current Linux and SSH coverage.

Use the default configuration for these checks and start with `make run`. Each `^G` means Ctrl+G followed by one key.

| Check | Expected result |
| --- | --- |
| Start at 120×36 and run `pwd` | Input goes to the 84×24 shell. Files and System share the right side. Ports opens below the shell. |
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
| Drag over shell text. Press Ctrl+G before clicking a panel name, heading, close button, Reset or Copy. | The terminal selects text. Menu clicks toggle, focus, close and reset panels. Copy copies and displays only the visible shell screen without panels or earlier scrollback. Returning to the shell restores drag selection. |
| Repeat with `mouse` set to true, then false. | True enables dashboard clicks from the shell. False leaves clicks to the terminal even in the menu. |

Repeat with `NO_COLOR=1 make run` and `LC_ALL=C make run`. Check that headings, the selected row and warnings remain distinguishable. At 80×24 and above, check that a thin frame surrounds one shortcut row. Below that size the footer uses one unframed row. Press Ctrl+G to see the five panels. Check that the arrow keys only move the highlight and Esc cancels. Verify the folder arrow, slash and DIR label with colors disabled.

## Step 2 · Terminal checks

In terminal focus the function keys, Enter, `q` and Ctrl+C go to the shell. Opening a panel or changing the layout preserves input focus.

Local checks on macOS arm64 with zsh covered Unicode input, Ctrl+C, Ctrl+D, a partial command across a layout change, scrollback, `stty size`, `less`, `vim`, window resizing and exit. A separate test used redirected stdin and an interactive controlling terminal.

- Compare `stty size` with the terminal rectangle before and after opening, resizing, hiding and closing panels.
- Check typing, Unicode, paste, Tab completion, arrows, Ctrl+R, Ctrl+C, Ctrl+L and literal `^G ^G`. Panel shortcuts must never leak into the shell.
- Run tmux inside shmate. Check Ctrl+B then c and Ctrl+B then d. The footer should show the menu bindings until detach. Repeat with shmate inside tmux and check that the outer client can still change windows.
- Run `less` and `vim` on a test file. Check cursor movement, alternate screen restoration and redraw after resizing.
- Check shell EOF, shell startup failure and confirmed application exit. The parent terminal must recover its cursor and input mode and the child process must be reaped.


## Steps 3 and 4 · Current panel checks

- Start a new session at 120×36. Files and Sys show the local directory and shell details.
- Run `cd internal/app` from the project root. Compare Files with `ls -a`. Verify that changing focus or the layout keeps the same shell PID.
- Run `sleep 1 && cd ..` and check the directory again without a manual refresh. In Files, select a text file, press Enter, scroll and press Esc. Repeat in each read-only mode and verify that Enter never displays contents.
- In Files, open a folder with Enter and go up with `h`. The folder just left is selected. Insert a file with `i` and check that the prompt gets its full path. Run `cd` in the shell and check that Files follows it again.
- Press `^G [` then `/` and search for a word on the live screen and in the scrollback. The current match is reversed and the others are underlined. Use `n` and `N` while a command keeps printing.
- Start and stop a local listener. With Ports visible, check the endpoint, PID and process name across updates. Hide panels with Zen and confirm that recurring reads stop.
- If Disk is closed, open it with `^G 4`. Compare the current filesystem totals with `df -h .`. Use `^G r` to refresh.
- On Linux, compare Sys with `/proc/loadavg`, `/proc/meminfo` and `/proc/uptime`. Refresh with `^G r`. Verify that values reflect the current namespace and host configuration.
- Compare Ports with `ss -lntu` in the same Linux network namespace or `/usr/sbin/lsof -nP -iTCP -sTCP:LISTEN -iUDP` on macOS. Exclude connected and unbound UDP sockets. Check partial and unavailable states with fixtures.
- Confirm that Cmds is labeled as a reference and that Enter with panel focus never sends a command to the PTY.

## Step 6 · Linux and SSH coverage

On 2026-12-13, the Go 1.26.0 Linux ARM64 build ran as a regular user over OpenSSH 9.2p1 on Debian 12.15. The client and server used TCP loopback inside one network-isolated container. The client ran in tmux with `TERM=xterm-256color` and the inner shell was Bash. This covers SSH transport and PTY negotiation. Separate machines and network latency were outside the test.

The repeatable test in `scripts/test-ssh.sh` checks Bash automatic startup and removal in a temporary home, the SSH listener and process in Ports, delayed directory tracking, file preview, a partially typed command across panel switches, a resize from 120×36 to 79×23 and back, `less`, confirmed exit, read-only production mode with a missing shell, and `stty -g` restoration. See [test prerequisites](../CONTRIBUTING.md#build-and-test).

Additional checks covered UTF-8 input, paste, completion, history, cursor movement, Ctrl+C, Ctrl+D, Vim during resize, failed shell startup and `--safe`. The production session used `NO_COLOR=1 LC_ALL=C`. Panel values were compared with `ss`, `df` and `/proc`. Two-second idle samples showed no additional CPU ticks for shmate with panels visible or hidden. After a separate client disconnect, shmate and Bash exited. The test used a child reaper because the container's PID 1 was `sleep`.

On Go 1.27.5 the Linux ARM64 race tests passed natively, and Linux AMD64 unit tests passed under emulation. The SSH checks above cover ARM64 only.
