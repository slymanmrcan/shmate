<h1 align="center">shmate</h1>

<p align="center">
  <strong>Check files, ports and RAM without losing the command you’re typing.</strong><br>
  One binary runs on the server inside your SSH session. Use <code>--production</code> for read-only panels.
</p>

<p align="center">
  <a href="README.tr.md">Türkçe</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="#updating">Updating</a> ·
  <a href="#keyboard">Shortcuts</a> ·
  <a href="https://slymanmrcan.github.io/shmate/">Interactive demo</a> ·
  <a href="https://github.com/slymanmrcan/shmate/releases/latest">Latest release</a> ·
  <a href="LICENSE">MIT</a>
</p>

![Linux demo with sample data. Files follows cd src and Ctrl+G then 4 switches from Ports to Disk.](docs/references/shmate.gif)

## Quick start

**Linux and macOS · x86-64 or ARM64** · Run locally or connect over SSH first. Install the [latest stable release](https://github.com/slymanmrcan/shmate/releases/latest) as a regular user. This runs the [installer](https://raw.githubusercontent.com/slymanmrcan/shmate/685ba76abd38e09dabd05e5c745cea3be6341235/install.sh) directly. It checks the archive against the release’s `SHA256SUMS`.

```sh
curl -qfsS https://raw.githubusercontent.com/slymanmrcan/shmate/685ba76abd38e09dabd05e5c745cea3be6341235/install.sh | sh -s -- --release
```

<details>
<summary>Verify the installer before running it</summary>

```sh
sh -eu <<'INSTALL'
url=https://raw.githubusercontent.com/slymanmrcan/shmate/685ba76abd38e09dabd05e5c745cea3be6341235/install.sh
file=$(mktemp)
trap 'rm -f -- "$file"' EXIT
curl -qfsS --proto '=https' --max-time 60 "$url" -o "$file"
if command -v sha256sum >/dev/null 2>&1; then
  hash=$(sha256sum < "$file")
else
  hash=$(shasum -a 256 < "$file")
fi
[ "${hash%% *}" = 6521c0c9ecd57935491d427f34cdb21a56330439eb5ffe7985163abe3151f454 ]
sh "$file" --release
INSTALL
```

The pinned SHA-256 checks the downloaded script. Checksums alone cannot authenticate the publisher. Both methods need `sh`, `curl`, `tar` with gzip support, `awk` and either `sha256sum` or `shasum`. Set `SHMATE_INSTALL_DIR` to an absolute directory to change the destination.

</details>

**Launch now** with `"$HOME/.local/bin/shmate"`. No `sudo` required.

**Want shmate to open on every SSH login?** If you use Bash or Zsh, run this once on the server. It starts an interactive shell on login.

```sh
"$HOME/.local/bin/shmate" --enable-ssh
```

Keep this connection open and test a second SSH login. To [turn off automatic startup](#start-automatically-on-ssh-login), run `"$HOME/.local/bin/shmate" --disable-ssh`.

### Add shmate to PATH

An **Installed** message showing `/home/ubuntu/.local/bin/shmate` means shmate is installed for the `ubuntu` account. The installer defaults to `$HOME/.local/bin` so you can install without `sudo`. It leaves other users’ programs and your shell profiles alone.

**For the current session**, run this if the shell cannot find shmate.

```sh
export PATH="$HOME/.local/bin:$PATH"
```

**For future SSH sessions**, first check whether your login profile already adds `~/.local/bin`. The export above lasts only for this session. Open a second SSH connection and run

```sh
command -v shmate
```

If you see the installed path, you're done. If nothing prints, run the installer's suggested command **once**. For example, if your Bash login profile is `~/.profile`, use

```sh
printf '\n%s\n' 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.profile
```

Reconnect and check `shmate --version`. Bash reads the first readable file among `~/.bash_profile`, `~/.bash_login` and `~/.profile`, in that order. The installer suggests that file for Bash and `~/.zshrc` or `$ZDOTDIR/.zshrc` for Zsh. For a custom install, substitute your chosen directory for `$HOME/.local/bin`.

**On a production host**, open read-only panels with a persistent **PROD** label. Use v0.2.0 or newer. **v0.1.0 ignores the flag and opens a shell.**

```sh
shmate --production
```

Without a PATH change, run `"$HOME/.local/bin/shmate" --production`. For an interactive shell, run `shmate` in a terminal at least 80×24.

## Updating

### v1.1.0 and later

If you used the installer, run these commands on the server as the user who installed shmate, without `sudo`. Restart shmate after updating.

```sh
shmate update
shmate --version
```

<details>
<summary>Update blocked by permissions (directory writable by group or others)</summary>

If you see `refusing to update in a directory writable by group or others`, check the installation path with `command -v shmate`.

If the path is `$HOME/.local/bin/shmate` and the directory is yours alone, remove group and other write access to the directory and retry.

```sh
chmod go-w "$HOME/.local/bin" && "$HOME/.local/bin/shmate" update
```

Leave shared and system directories unchanged. For custom installs, you must own the `shmate` file. Neither the file nor its directory may be writable by the group or other users.

</details>

shmate never checks for updates at startup or in the background. Only `shmate update` requests release information from GitHub. If a newer stable release exists, it downloads the matching archive and verifies its SHA-256 checksum, version and platform before replacing the executable in place. A failed download or verification leaves the old file intact. Existing sessions keep running their current version. The next launch uses the new version.

- **Homebrew** users should run `brew update && brew upgrade slymanmrcan/shmate/shmate`.
- **Offline servers** can use the new release’s `install.sh`, `SHA256SUMS` and matching `.tar.gz` in one directory. Run `sh ./install.sh --from-dir .` there. Repeat with the previous trusted package to roll back. If you enabled SSH startup, run `shmate --disable-ssh` before rolling back to v1.0.0.
- **Custom installs** update at the path of the running executable. When reinstalling with the script, use the same `SHMATE_INSTALL_DIR` as before.

### Upgrading from v1.0.0

v1.0.0 has no `shmate update` command. If you used the installer, run these commands once on the server as the same user. No uninstall or `sudo` is required. The installer replaces `~/.local/bin/shmate` and preserves your settings and SSH profile.

```sh
curl -qfsS https://raw.githubusercontent.com/slymanmrcan/shmate/685ba76abd38e09dabd05e5c745cea3be6341235/install.sh | sh -s -- --release
"$HOME/.local/bin/shmate" --version
```

After verifying the version, use `"$HOME/.local/bin/shmate" --production` on a production server. Upgrading leaves SSH auto-start disabled unless you enable it yourself.

## Other installation methods

<details>
<summary>Install with Homebrew</summary>

The project hosts its own [formula](Formula/shmate.rb). Review it before trusting it. Skip the trust command if your Homebrew version predates `brew trust`.

```sh
brew tap slymanmrcan/shmate https://github.com/slymanmrcan/shmate.git
brew trust --formula slymanmrcan/shmate/shmate
brew install slymanmrcan/shmate/shmate
```

Launch with `shmate` or `shmate --production`.

</details>

**macOS or Linux from source** · Try the latest release with Go 1.26.0 or newer.

```sh
go run github.com/slymanmrcan/shmate/cmd/shmate@latest
```

<details>
<summary>Install with Go or try one binary on an offline server</summary>

Run `make install` in the checkout for the current source. For the latest published version use `GOBIN="$HOME/.local/bin" go install github.com/slymanmrcan/shmate/cmd/shmate@latest`. Repeat to update or remove the executable to uninstall.

To build locally for Linux, replace `user@server` and choose the server’s architecture (`amd64` or `arm64`).

```sh
make build-linux
ssh user@server 'mkdir -m 700 shmate-demo' &&
  scp bin/shmate-linux-amd64 user@server:shmate-demo/shmate &&
  ssh -t user@server '~/shmate-demo/shmate'
```

For packaged installs, transfer `install.sh`, `SHA256SUMS` and the matching archive from `make package-linux` together. Run `sh ./install.sh --from-dir .` on the server.

</details>

## Try it

1. Inside shmate, run `cd /tmp`. **Files** follows your shell.
2. Type `echo hello` without pressing Enter. Press **Ctrl+G**, release, then press **4** to see Disk. Press **Ctrl+G** then **3** to return to Ports.
3. Press **Enter**. Your original command runs. Press **Ctrl+Q** and confirm with **Y** to quit.

Interactive mode starts a new login shell using `$SHELL` or `/bin/sh`. Typed and pasted commands run with your permissions. Exiting can interrupt jobs. shmate needs no background service and opens no listening port.

**SSH login message (MOTD)** · Interactive SSH sessions show the cached text from `/run/motd.dynamic` and `/etc/motd` before the shell prompt. shmate skips duplicate messages, honors `~/.hushlogin` and never runs login message scripts. With the terminal focused, press **Ctrl+G** then **m** to read the message again. Use **PgUp/PgDn** to scroll and **Esc** to return. An existing shortcut assigned to **m** takes priority.

## Read-only modes

Both `--safe` and `--production` show the startup directory, ignore pasted input and start no shell or PTY. **PROD** is a label you select manually. Press **r** to refresh, **Tab** to focus a panel, **Esc** to return and **q** then **Y** to exit.

## Copy with panels open in Ghostty

On a Mac with Ghostty 1.4 and OpenSSH supporting `Match sessiontype`, the main terminal keeps its own scrollback. Files and System run on the right, with Ports, Disk and Commands below the shell. With the shell focused, **⌘A → ⌘C** selects and copies that terminal’s text, which can include earlier commands.

**One-time setup.** Install this build at a stable path on the Mac and at `~/.local/bin/shmate` on the Linux host. Run this on the Mac with your usual SSH alias or address, omitting the username.

```sh
shmate --enable-ghostty myserver
```

Connect as usual with `ssh myserver` or `ssh user@myserver`. macOS may ask for permission to control Ghostty the first time. Files follows `cd` in that login. Click the bottom tabs or use **Tab** inside their split. Panel shortcuts only apply in the focused split. Both splits are read-only and file previews are disabled. Leaving the shell with `exit` closes its panels.

Undo on the Mac with `shmate --disable-ghostty myserver`. These options manage the shmate rule for the given name in `~/.ssh/config`. The server’s `--enable-ssh` hook is optional and skipped for this login. The Linux host needs Bash or Zsh, OpenSSH allowing three sessions per connection and access to the same user’s shell directory through `/proc`. See [SSH settings and limitations](SECURITY.md#native-ghostty-splits).

## Keyboard

**To quit**, press **Ctrl+G**, release, then press **q** and **y**. In a panel or read-only mode, press **q** then **y**. **Esc** or **Enter** cancels. If shmate started automatically on SSH login, quitting returns you to your original shell.

Press **Ctrl+Q** when the footer shows **Ctrl+Q Quit**. To quit with the mouse, open the **Ctrl+G** menu and click **Quit**, then **Y Quit** or **Cancel**.

**Select text** · With the shell focused, drag over the text and use your terminal’s copy shortcut (**⌘C** on Mac). The panels can stay open. Press **Ctrl+G** to enable panel clicks. Return to the shell with **Esc** to select text again. A selection across several lines can include the right panel.

**Copy only the visible screen without panels** · At the shell prompt (or while viewing history with **Ctrl+G** then **[**), press **Ctrl+G**, release it, then press **c** or click **Copy**. shmate copies only the currently visible terminal rows to your clipboard (via OSC 52 where supported) and displays just those rows on the alternate screen without panels, footer, or earlier scrollback. Use your terminal’s **Select All** and **Copy** shortcuts or drag with the mouse to pick specific lines. Press **Esc** to return to the same shell. Earlier scrollback and outer terminal history stay excluded.

**Using tmux and other programs** · With terminal focus, **Ctrl+B** and **Ctrl+A** pass through by default. shmate also passes **Ctrl+Q** and distinct **Ctrl+digit** events to a detected foreground program. Press **Ctrl+G** once for shmate’s menu or twice to send Ctrl+G to the program. Press **Ctrl+G** then **Ctrl+Q** to send Ctrl+Q to the shell prompt. If an outer program captures Ctrl+G first, choose an unused binding for `shortcuts.menu` in your [configuration](config.example.json).

Press **Ctrl+G**, then press a key or click a panel name. Files and System open on the right. Ports, Disk and Commands share the bottom pane.

Click a bottom tab to switch panels while keeping your unfinished command. Click the active tab to focus it. The divider shows CPU and RAM usage when System is open and filesystem usage for the current directory when Files or Disk is open. Where space permits, System also plots the last eight CPU and RAM samples.

| Key | Action |
| --- | --- |
| `1` Files | List up to 256 entries with sizes, permissions and owner IDs. Open folders with Enter and go up with `h`. |
| `2` System | Check host, OS, local IP, CPU, RAM and shell details. Linux also shows load, uptime, updates and reboot status. |
| `3` Ports | Show up to 256 local TCP listeners and unconnected UDP sockets. |
| `4` Disk | Inspect mounted filesystems with usage bars, used/available/total space, and `c` mount-path copy. |
| `5` Commands | Browse Linux examples. Selecting one never sends it to the shell. |
| `Tab`, `r`, `x`, `d` | Switch focus, refresh visible panels, close the active panel or change detail. |
| `z`, `0` | Hide or restore panels, or reset the startup layout. |
| `v`, `h`, `s` | Show Files, the bottom pane or both right panels. |
| `[`, `Ctrl+G`, `q` | Browse scrollback (`/` searches it and the live screen, `n`/`N` older/newer match, `Ctrl+G c` copy screen), send Ctrl+G to the shell or quit. |

With a panel focused, use **Tab** or **Shift+Tab** to move between panels, arrows or **j/k** to scroll and **Esc** to return. When the footer shows **Ctrl + number**, use **Ctrl+1–5**, **Ctrl+9** and **Ctrl+0** directly. Below 80×24 the panels hide until you resize.

### File previews and live data

- **Files** follows delayed directory changes too. In interactive mode, press **Ctrl+G**, then **Tab**, then **1**. Select a regular text file and press **Enter** to preview up to 64 KiB. Scroll with **j/k**, **PgUp/PgDn** or **g/G**. **Esc** returns to the list, then **Esc** returns to the shell. Press **Enter** on a folder, or a link to one, to open it in the panel and **h** or **Backspace** to go up. The path shows `[browse]` and your shell stays where it is. **Esc** returns Files to the shell directory, and so does the next `cd`. In the list, press **/** to filter by name (**Enter** applies, **Esc** clears), **.** to toggle dotfiles, **c** to copy the full path (via OSC 52), or **i** in interactive mode to insert the shell-quoted name (the full path while browsing) at your prompt without pressing Enter. In previews, symlinks, special files, NUL bytes and invalid UTF-8 are rejected. The preview can show secrets. Both read-only launch modes keep file contents hidden and disable browsing and prompt insertion.
- **System** updates CPU usage and RAM every two seconds. Linux calculates CPU usage from consecutive samples, so the first reading shows `--`. macOS uses a one-second sample from `/usr/sbin/iostat`.
- **IP** prefers the SSH server address when it matches a local interface. **UPDATES** reads Ubuntu’s cached count from `/var/lib/update-notifier/updates-available`. A dash means the count is unavailable or unrecognized. **REBOOT** checks for `/run/reboot-required`. These checks make no network requests and never run a package manager.
- **Ports** updates every three seconds. Focus it with **Ctrl+G**, then **Tab**, then **3** to see the bind scope and visible PIDs and process names. Press **/** to filter by port, address, protocol, scope or process name, and **c** to copy the selected endpoint (via OSC 52). A dash means the owner is unknown. Shared endpoints can have multiple owners. Permissions, scan limits and processes exiting during a refresh can leave that list incomplete.
- **Disk** calculates usage like `df`: space reserved for root counts as unavailable, and a device mounted in several places appears once. A network mount that does not answer within a second shows **not responding**.
- **Commands** offers a read-only Linux reference catalog. Press **/** to filter by command, category or description, and **c** to copy the selected command to your clipboard (via OSC 52). Commands are never sent to the shell automatically.

Automatic checks pause when the corresponding panels are hidden, including in Zen mode.

The footer marks interactive SSH sessions with **SSH**. Focus a list to see your position. **LOCAL** means loopback, **ANY** means all interfaces for that address family and **BOUND** means a specific address. Click a file, port or command to select it. The wheel scrolls the focused list or preview. Clicking never opens a file or runs a command.

### Start automatically on SSH login

Auto-start is off by default. **It opens an interactive shell.** For read-only monitoring, run `shmate --production`. To enable auto-start, run this once on the server as the account that logs in. Substitute your installed path if different.

```sh
"$HOME/.local/bin/shmate" --enable-ssh
```

Leave this connection open and try a second `ssh user@server`. Closing shmate returns to the original login shell. Ordinary remote commands, SCP, SFTP and local terminals skip startup. To skip it for one login, use `ssh -t user@server 'env SHMATE_DISABLE=1 "$SHELL" -il'`. To remove the startup block on the server, run

```sh
"$HOME/.local/bin/shmate" --disable-ssh
```

If you see `expected a regular profile owned by this user`, check the profile named in the error. You must own it, it must have no symbolic or hard links, and the group and other users must have no write access. If the error names your own `~/.profile` and only the write permissions are wrong, run `chmod go-w "$HOME/.profile"` and retry.

Setup uses `$SHELL`. Bash uses the first existing login file in the order `~/.bash_profile`, `~/.bash_login`, `~/.profile`, creating `~/.profile` if necessary. Zsh uses `.zlogin` in the exported `ZDOTDIR` or your home directory. The command prints the affected path. It records the absolute binary path, so rerun setup after moving the executable. Existing profile commands can run twice because shmate opens its own login shell. Use `SHMATE_ACTIVE` to skip repeated initialization. See [operating boundaries](SECURITY.md#operating-boundaries).

## Startup layout

Copy [config.example.json](config.example.json) to `~/.config/shmate/config.json` and restart. Set `"bottom": "disk"` to replace Ports or customize `shortcuts`. Quit confirmation is on by default.

Omit `mouse` for native shell selection and panel clicks via **Ctrl+G**. Setting `"mouse": true` sends clicks to shmate even while the shell has focus, which blocks ordinary drag selection. Setting `"mouse": false` leaves the mouse to the terminal even in menus and panels.

<details>
<summary>Refresh, data sources and limits</summary>

Panels refresh when opened or on request. Files and Disk refresh every two seconds while visible, even in the same directory. They also refresh shortly after Enter in the shell. Disk alone skips the file listing. Linux uses `/proc`, which can reflect host resources inside containers. macOS uses `/usr/sbin/lsof` for the shell directory and visible sockets. Its RAM estimate subtracts free and file-backed pages from physical memory using `sysctl`.

`256+` and `Partial list` indicate incomplete results. Socket reads are capped at 1 MiB per Linux table or macOS snapshot. Permissions may hide sockets. A local binding alone cannot tell you whether a port is reachable remotely. Keep your existing permissions.

</details>

[SSH test coverage](docs/ROADMAP.md#step-6--linux-and-ssh-coverage) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT license](LICENSE)
