# shmate

[Türkçe](README.tr.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT license](LICENSE)

shmate puts read-only server information beside your interactive shell. Change directories and the file list follows you. Check memory, listening sockets or disk space without losing your prompt or shell history.

**Early preview.** shmate runs inside a terminal on Linux or macOS. For a remote server, start it **on the server after connecting over SSH**. Running `ssh` inside a local shmate session keeps the panels on the local machine. Linux over SSH still needs end-to-end validation.

## Install from source

On Linux or macOS, use Go 1.27.5 or newer. Run the installer as your regular user.

```sh
git clone https://github.com/slymanmrcan/shmate.git
cd shmate
sh ./install.sh
"$HOME/.local/bin/shmate"
```

The installer builds the checkout and replaces only the `shmate` executable in `~/.local/bin`. It leaves shell profiles alone. If that directory is on your PATH, run `shmate` from any interactive terminal. Set `SHMATE_INSTALL_DIR` to an absolute directory to change the destination. Re-run the same command to update. To uninstall, remove the installed executable. With Make, use `make install` for the same installation or `make run` to try the checkout without installing.

## First session

By default, all four regions open at 80×24 or larger. You can start typing immediately. Files and System appear on the right. Below the shell you get Ports on Linux and Disk on macOS.

1. Run `cd internal/app` and watch Files follow the shell.
2. Click **Files** in the footer to toggle the panel. Click **[×]** to close it. With the keyboard, use **Ctrl+1** if the footer shows **Ctrl + number**, or press **Ctrl+G** then **1**.
3. Click a panel heading or press **Ctrl+G** then **Tab** to focus a panel. **Tab** moves to the next visible panel. Click the shell or press **Esc** to return.
4. Click **Hide** for a full-size terminal. **Restore** brings back the panels you left open.
5. Press **Ctrl+G** then **q** to close shmate and its shell immediately.

shmate starts an interactive login shell using `$SHELL` or `/bin/sh`. Your startup files run as usual. **Only the panels are read-only.** Shell commands and pasted text run with your account's permissions. Use a regular account and try a disposable session first. shmate opens no network listener and requires no agent, service or SSH key configuration.

## Install on a Linux server

The package installer detects x86-64 and ARM64. It needs `sh`, `tar` with gzip support, `awk`, `sha256sum` and standard Linux utilities. The server needs neither Go nor Make. It verifies the selected archive against `SHA256SUMS` before replacing the executable. Use a trusted script and packages. A checksum from the same source checks integrity but cannot authenticate the publisher.

### Transfer your own build

This works before the first GitHub release. On your development machine, build both architectures and copy the installer, manifest and archives. Replace `user@server` with your SSH destination.

```sh
make package-linux
ssh user@server 'mkdir -p shmate-setup'
scp bin/install.sh bin/SHA256SUMS bin/shmate-linux-*.tar.gz user@server:shmate-setup/
ssh user@server
```

In the SSH session, run the following commands.

```sh
cd ~/shmate-setup
sh ./install.sh --from-dir .
"$HOME/.local/bin/shmate"
```

### Install a published release

Once a [GitHub release](https://github.com/slymanmrcan/shmate/releases) includes `install.sh`, `SHA256SUMS` and both Linux archives, download and review its installer. Use `sh ./install.sh --release` for the latest stable release or `sh ./install.sh --release TAG` for a specific tag starting with `v`, including prereleases. These modes use `curl` over HTTPS. If no release exists yet, use the checkout or transfer your own build above.

## Startup layout

shmate reads `~/.config/shmate/config.json` once on the machine where it runs. Without this file it starts with four panes. It never creates or edits your settings.

To customize the layout, copy the [example](config.example.json) from the project directory. These commands preserve an existing file.

```sh
mkdir -p "$HOME/.config/shmate"
cp -n config.example.json "$HOME/.config/shmate/config.json"
```

| Field | Values |
| --- | --- |
| `files` | Show Files on the right with `true` (default) or hide it with `false`. |
| `system` | Show System on the right with `true` (default) or hide it with `false`. |
| `bottom` | Choose `"ports"`, `"disk"`, `"commands"` or `"none"`. The default `"auto"` selects Ports on Linux and Disk on macOS. |

Omitted fields keep their defaults. For a shell-only start, set both switches to `false` and `bottom` to `"none"`. Invalid settings produce an error with the file path before shell startup. Restart shmate to apply edits.

## Exit and shortcut settings

Set `confirm_quit` and `shortcuts` in the same JSON file. This example changes the menu key to **Ctrl+O**, quit to **e** and Files to **f**.

```json
{
  "confirm_quit": false,
  "shortcuts": {
    "menu": "ctrl+o",
    "quit": "e",
    "files": "f"
  }
}
```

- `confirm_quit` defaults to `false`. In the menu or a focused panel, the quit key ends the session immediately. At the shell prompt, ordinary letters go to the shell. Set this option to `true` to require **Y** to quit. **Esc** or **Enter** cancels the prompt.
- Use `ctrl+letter` for `menu`. H, I, J and M can overlap with terminal editing keys and are unavailable. Press the menu shortcut twice to send it to the shell.
- Other keys in `shortcuts` use one visible ASCII character. `focus` also accepts `"tab"`. Panel selection, quit, refresh and close also work directly inside panels, where `j`, `k`, `g` and `G` are reserved for navigation.
- `direct_shortcuts` sets independent **Ctrl+digit** bindings. For example, `"direct_shortcuts": {"files": "ctrl+6", "hide": ""}` moves Files to **Ctrl+6** and disables the direct Hide key. The menu keeps its own keys.
- Mouse controls are on by default. Set `"mouse": false` for native terminal selection and keyboard-only panel controls. Below 80×24 shmate releases the mouse automatically.
- The [example file](config.example.json) lists every binding. Override only the ones you need. shmate reports duplicate keys at startup. The tables below show defaults and the interface shows your current bindings.

## Panels

| After Ctrl+G | Panel | What it shows |
| --- | --- | --- |
| **1** | Files | Metadata for up to 256 entries in the shell directory. Folders come first and end in `/`. A `256+` badge marks a partial listing. Change density to see permissions and numeric owner IDs. |
| **2** | System | Host, OS, architecture, logical CPUs, terminal colors, shell, PTY size and PID. Linux also shows estimated RAM used / total, 1/5/15-minute load averages and uptime. |
| **3** | Ports | On Linux, local IPv4 and IPv6 TCP listeners and unconnected UDP sockets. Addresses describe local bindings. Reachability from another machine depends on network and firewall configuration. |
| **4** | Disk | Used, available and total space on the filesystem containing the shell directory. No recursive disk scan. |
| **5** | Commands | A static Linux command reference. Selecting an entry never inserts or runs it. Review commands and risk markers before typing anything. |

**Refresh.** Panels take snapshots on open. Press **Ctrl+G** then **r** to refresh visible data, or **r** in panel focus. Files and Disk also refresh shortly after Enter in the shell. Refresh manually after long-running commands. Hidden panels do not poll.

**Data limits.** Files and Disk resolve the shell directory via `/proc/<pid>/cwd` on Linux or `/usr/sbin/lsof` on macOS. Linux metrics come from `/proc` and can reflect the host's resources in a container. Missing metrics show `-`. Ports reads up to 1 MiB per socket table and shows at most 256 rows in the current network namespace. `Partial list` indicates a limit, missing table or unreadable row. `Socket data unavailable` means no table could be read. Ports requires Linux. Process ownership and continuous monitoring are outside this preview.

## Keyboard

When the footer shows **Ctrl + number**, press **Ctrl+1–5** to toggle the corresponding panels, **Ctrl+9** to hide or restore them, and **Ctrl+0** to reset the layout. The footer underlines open panels. shmate recognizes distinct Ctrl+digit events and leaves plain digits and Esc alone in the shell. Some terminals send the same bytes for both, so use the menu if the shortcut types a number or acts like another key.

**Ctrl+G** works in either mode. Press and release it, then click a panel name, use the arrows and **Enter**, or press a key below. **Esc** cancels. With terminal focus, function keys go directly to the shell.

| After Ctrl+G | Action |
| --- | --- |
| **1–5** | Open or close a panel. Ports, Disk and Commands share the space below the shell. |
| **Tab** | Switch between shell and panel input. |
| **z** | Hide or restore the open panels. |
| **0** | Restore this session’s startup layout. |
| **v**, **h**, **s** | Show Files alone, the bottom panel alone or both right panels. |
| **x**, **d**, **r** | Close the active panel, change detail or refresh visible data. |
| **[** | Browse terminal history with arrows or Page Up/Down. Esc returns. |
| **Ctrl+G** | Send a literal Ctrl+G to the shell. |
| **q** | Close shmate and its shell immediately. |

**In a panel**, Tab and Shift+Tab cycle visible panels. Press 1–5 to select a panel and open it if needed. Use arrows or j/k in lists and g/G for the ends. **x** closes the panel, **Esc** or **Ctrl+C** returns to the shell and **q** quits shmate.

Below 80 columns or 24 rows the shell takes over. Resizing back restores only the open panels. Ending the shell with `exit` or **Ctrl+D** at an empty prompt also ends shmate.

## Troubleshooting

- **No interactive terminal** — Open an interactive SSH session. If launching shmate directly with an SSH command, allocate a PTY with `ssh -t user@server '~/.local/bin/shmate'`.
- **Already running** — Exit the nested shell first or open another terminal tab. shmate sets `SHMATE_ACTIVE=1` in its child shell to prevent accidental nesting.
- **Colors or borders** — Check the System panel's `COLORS` row. If it shows `Monochrome`, check for `NO_COLOR=1` or `TERM=dumb` in the terminal that launched shmate. On a 256-color terminal, try `env -u NO_COLOR TERM=xterm-256color ./bin/shmate` from the project directory for one session. The inner shell always uses `TERM=xterm-256color`. Use `LC_ALL=C` for ASCII interface glyphs.
- **No data** — Check the panel's platform requirements and your current namespace. Restricted environments can hide process or filesystem metadata. Keep existing permissions in place.

## Development

```sh
make test
go vet ./...
go test -race ./...
make build          # bin/shmate
make build-linux    # bin/shmate-linux-amd64 and bin/shmate-linux-arm64
make package-linux  # Linux tarballs, installer, notices and bin/SHA256SUMS
```

See the [contributor guide](CONTRIBUTING.md) for the code map and checks. The [roadmap](docs/ROADMAP.md) separates implemented behavior from planned work. The [brief](docs/BRIEF.md) and [design specification](DESIGN.md) describe the target experience.

shmate is distributed under the [MIT license](LICENSE). Keep the copyright and permission notice with copies or substantial portions. Linux archives include third-party licenses and notices.
