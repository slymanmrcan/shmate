<h1 align="center">shmate</h1>

<p align="center">
  <strong>Is port 8080 taken? Check without losing the command you’re typing.</strong><br>
  Your shell, with files, ports and system stats right beside it.<br>
  <em>Dosyalar, portlar ve sistem bilgileri terminalinin hemen yanında.</em>
</p>

<p align="center">
  <a href="README.tr.md"><strong>🇹🇷 Türkçe rehber</strong></a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="#linux-packages">Linux packages</a> ·
  <a href="#keyboard">Shortcuts</a> ·
  <a href="https://github.com/slymanmrcan/shmate/releases/tag/v0.2.0">v0.2.0</a> ·
  <a href="LICENSE">MIT</a>
</p>

![Linux demo with sample data. The file list updates after cd src, then the Ctrl+G menu switches Ports to Disk.](docs/references/shmate.gif)

## Quick start

> [!WARNING]
> **Need [read-only mode](#read-only-modes)?** Add `--production` at the end of the first line of the Linux block below. Without it, the installer starts an interactive shell. Older v0.1.0 binaries ignore both mode flags and always open a shell.

**Linux · x86-64 and ARM64** — [v0.2.0](https://github.com/slymanmrcan/shmate/releases/tag/v0.2.0) runs without Git or Go. For a remote host, connect over SSH first. Use the **Copy** button on this code block and paste the whole block into your terminal as a regular user.

```sh
sh -eu <<'INSTALL' && "${SHMATE_INSTALL_DIR:-$HOME/.local/bin}/shmate"
url=https://raw.githubusercontent.com/slymanmrcan/shmate/7bdc36f1735cfc86ac63b6e82b55430f8a6ebf00/install.sh
file=$(mktemp)
trap 'rm -f -- "$file"' EXIT
curl -qfsS --proto '=https' --max-time 60 "$url" -o "$file"
printf '%s  %s\n' 9e23b5a8e406b2138c67160e1981200d4980fa270ce8b82799657a7e369c26a9 "$file" | sha256sum -c -
sh "$file" --release v0.2.0
INSTALL
```

[Read the installer](https://raw.githubusercontent.com/slymanmrcan/shmate/7bdc36f1735cfc86ac63b6e82b55430f8a6ebf00/install.sh) · [Browse Linux packages](https://github.com/slymanmrcan/shmate/releases/tag/v0.2.0)

The last `INSTALL` line closes the block. The command downloads the script from a fixed commit and checks its SHA-256 before running it. The script checks the Linux archive against the release’s `SHA256SUMS` and installs shmate in `~/.local/bin` by default. shmate starts only if installation succeeds.

Next time, run `"$HOME/.local/bin/shmate"`. Panels show the machine running shmate. Use an **80×24** or larger terminal for all four panes.

**macOS or Linux with Go 1.27.5+** — Try shmate without installing. Go downloads and builds the source in its cache.

```sh
go run github.com/slymanmrcan/shmate/cmd/shmate@v0.2.0
```

<details>
<summary>🇹🇷 Türkçe hızlı başlangıç</summary>

Linux’ta ilk komut hazır paketi indirir. macOS’ta Go ile ikinci komutu kullan. Sunucuda çalışacaksan önce SSH ile bağlan.

- <kbd>Ctrl</kbd>+<kbd>G</kbd> ardından <kbd>4</kbd> ile disk kullanımına bak.
- <kbd>Ctrl</kbd>+<kbd>G</kbd> ardından <kbd>z</kbd> ile panelleri gizle veya geri getir.
- İşin bitince <kbd>Ctrl</kbd>+<kbd>G</kbd> ardından <kbd>q</kbd> ile çık. Bu işlem kabuğu da kapatır.

[Sunucuya kaynak kod indirmeden kurulum](README.tr.md#linux-paketleri) · [Türkçe rehber](README.tr.md)

</details>

<details>
<summary>📌 Install with Go</summary>

```sh
GOBIN="$HOME/.local/bin" go install github.com/slymanmrcan/shmate/cmd/shmate@latest &&
  "$HOME/.local/bin/shmate"
```

Run `shmate` from anywhere if `~/.local/bin` is on your `PATH`. Repeat the install command to update. Remove the installed executable to uninstall.

</details>

<details>
<summary>🛠️ Build from a checkout</summary>

```sh
git clone https://github.com/slymanmrcan/shmate.git &&
  cd shmate && sh ./install.sh && "$HOME/.local/bin/shmate"
```

Use `make run` for a local build without installing. `make install` runs the same installer. It replaces only the `shmate` executable and leaves shell profiles alone. Set `SHMATE_INSTALL_DIR` to an absolute directory for a different destination.

</details>

## Read-only modes

After installing v0.2.0 in the default location, start the production view with this command.

```sh
"$HOME/.local/bin/shmate" --production
```

| With `~/.local/bin` on `PATH` | What opens |
| --- | --- |
| `shmate` | An interactive login shell with panels |
| `shmate --safe` | A read-only overview and panels, with no shell or PTY |
| `shmate --production` | The same read-only view with a persistent red **PROD** label, also legible without color |

Both read-only modes ignore pasted text and cannot switch to a shell. Files and Disk use the directory where you started shmate. Press **r** to refresh visible panels, **Tab** to focus one, **Esc** to return and **q** then **Y** to quit. The label is chosen at launch. It does not detect the environment. Exit and run the program without flags to start a shell.

## Take it for a spin ☕

1. Type `cd /tmp`. Watch **Files** follow along.
2. Start typing `echo hello` and pause before Enter. Press <kbd>Ctrl</kbd>+<kbd>G</kbd>, release, then press <kbd>z</kbd> to hide the panels. Repeat the sequence to bring them back. Your line is still there.
3. Click **Disk** to toggle it, or open the menu and press <kbd>4</kbd>. Click a panel heading to focus it, then press <kbd>Esc</kbd> to return to the shell.
4. Finish your work, then press <kbd>Ctrl</kbd>+<kbd>G</kbd> followed by <kbd>q</kbd>. Confirm with **Y** if prompted.

> [!IMPORTANT]
> **Interactive mode runs a real shell.** Commands and pasted text run with your account’s permissions. Quitting closes the shell and may interrupt running jobs. Since v0.2.0, shmate asks before quitting by default.

In interactive mode shmate starts `$SHELL` (or `/bin/sh`) as an interactive login shell with your usual startup files. It opens no network listener and needs no agent or service. This is an early preview. Try it as a regular user in a separate session. SSH tests used a disposable Debian ARM64 container. Test your own host separately.

## Linux packages

The installer needs `sh`, `curl`, `tar` with gzip support, `awk`, `sha256sum` and standard Linux utilities. Use a trusted source. A checksum verifies file integrity. It cannot authenticate the publisher.

- **Updates** — Download and review `install.sh` from [GitHub Releases](https://github.com/slymanmrcan/shmate/releases). Run `sh ./install.sh --release` for the latest stable version or `sh ./install.sh --release v0.2.0` for this one.
- **Custom location** — Run `export SHMATE_INSTALL_DIR="$HOME/bin"` before the quick start to install and launch shmate from `~/bin`. You can use any absolute directory.
- **Offline server** — Transfer a build as shown below. The server can skip `curl` in this mode.

<details>
<summary>📦 Transfer a build from your computer</summary>

From a checkout on your development machine, replace `user@server` with your SSH destination.

```sh
make package-linux
ssh user@server 'mkdir -p shmate-setup'
scp bin/install.sh bin/SHA256SUMS bin/shmate-linux-*.tar.gz user@server:shmate-setup/
ssh user@server
```

In the SSH session, install and start shmate.

```sh
cd ~/shmate-setup && sh ./install.sh --from-dir . && "$HOME/.local/bin/shmate"
```

</details>

## Five panels, one shell

Press <kbd>Ctrl</kbd>+<kbd>G</kbd>, then a number. Files and System sit on the right. Ports, Disk and Commands take turns below the shell. Linux starts with Ports, macOS with Disk.

| Key | Panel | What you can check |
| --- | --- | --- |
| `1` | 📁 **Files** | What’s in this directory? See sizes, permissions and numeric owner IDs. |
| `2` | 🖥️ **System** | Which host and shell am I in? Check CPUs, terminal size, colors and PID. Linux adds RAM, load and uptime. |
| `3` | 🔌 **Ports** | Is anything listening on 8080? See local TCP listeners and unconnected UDP sockets on Linux. |
| `4` | 💾 **Disk** | How much space is left on this filesystem? Check used, available and total space. |
| `5` | 📖 **Commands** | How did that command go? Browse Linux examples. Selecting one never runs it or inserts it into the shell. |

**Refresh** with <kbd>Ctrl</kbd>+<kbd>G</kbd> then <kbd>r</kbd>, or just <kbd>r</kbd> in a panel. Panels read data when opened. Files and Disk also refresh shortly after Enter in the shell. Refresh manually after long jobs. Hidden panels stay idle.

<details>
<summary>Where the numbers come from</summary>

Files shows up to 256 entries, folders first. `256+` marks a partial list. Files and Disk locate your directory via `/proc/<pid>/cwd` on Linux or `/usr/sbin/lsof` on macOS. Disk reads filesystem totals without scanning subdirectories.

Linux metrics come from `/proc` and can reflect the host’s resources in a container. Missing values show `-`. Ports reads up to 1 MiB per socket table and shows at most 256 rows in the current network namespace. A local binding alone does not establish external reachability. `Partial list` indicates a limit, missing table or unreadable row. `Socket data unavailable` means no table could be read. Process ownership and continuous monitoring are outside this preview.

</details>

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
| **q** | Request exit. Confirm with **Y**, cancel with **Esc** or **Enter**. |

**In a panel**, Tab and Shift+Tab cycle visible panels. Press 1–5 to select a panel and open it if needed. Use arrows or j/k in lists and g/G for the ends. **x** closes the panel, **Esc** or **Ctrl+C** returns to the shell and **q** quits shmate.

Below 80 columns or 24 rows the shell takes over. Resizing back restores only the open panels. Ending the shell with `exit` or **Ctrl+D** at an empty prompt also ends shmate.

## Startup layout

Settings live in `~/.config/shmate/config.json`. To start with Disk below the shell and ask before quitting, use this example.

```json
{
  "bottom": "disk",
  "confirm_quit": true
}
```

Restart shmate to apply changes. [See all settings](config.example.json)

<details>
<summary>⚙️ Panel, mouse and shortcut settings</summary>

Without a config file shmate starts with four panes. It never creates or edits your settings.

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

Omitted fields keep their defaults. For a shell-only start, set both switches to `false` and `bottom` to `"none"`. Invalid settings produce an error with the file path before shell startup.

### Exit and shortcut settings

Set `confirm_quit` and `shortcuts` in the same JSON file. This example changes the menu key to **Ctrl+O**, quit to **e** and Files to **f**.

```json
{
  "confirm_quit": true,
  "shortcuts": {
    "menu": "ctrl+o",
    "quit": "e",
    "files": "f"
  }
}
```

- `confirm_quit` defaults to `true` in v0.2.0. An explicit `false` keeps immediate exit. This prompt covers shmate’s quit shortcut. It cannot prevent shell exit, Ctrl+D or SSH disconnection.
- Use `ctrl+letter` for `menu`. H, I, J and M can overlap with terminal editing keys and are unavailable. Press the menu shortcut twice to send it to the shell.
- Other keys in `shortcuts` use one visible ASCII character. `focus` also accepts `"tab"`. Panel selection, quit, refresh and close also work directly inside panels, where `j`, `k`, `g` and `G` are reserved for navigation.
- `direct_shortcuts` sets independent **Ctrl+digit** bindings. For example, `"direct_shortcuts": {"files": "ctrl+6", "hide": ""}` moves Files to **Ctrl+6** and disables the direct Hide key. The menu keeps its own keys.
- Mouse controls are on by default. Set `"mouse": false` for native terminal selection and keyboard-only panel controls. Below 80×24 shmate releases the mouse automatically.
- The [example file](config.example.json) lists every binding. Override only the ones you need. shmate reports duplicate keys at startup. The shortcut tables show defaults and the interface shows your current bindings.

</details>

<details>
<summary>🔧 Troubleshooting</summary>

- **No interactive terminal** — Open an interactive SSH session. If launching shmate directly with an SSH command, allocate a PTY with `ssh -t user@server '~/.local/bin/shmate'`.
- **Already running** — Exit the nested shell first or open another terminal tab. shmate sets `SHMATE_ACTIVE=1` in its child shell to prevent accidental nesting.
- **Colors or borders** — Check the System panel's `COLORS` row. If it shows `Monochrome`, check for `NO_COLOR=1` or `TERM=dumb` in the terminal that launched shmate. On a 256-color terminal, try `env -u NO_COLOR TERM=xterm-256color "$HOME/.local/bin/shmate"` for one session after installing. The inner shell always uses `TERM=xterm-256color`. Use `LC_ALL=C` for ASCII interface glyphs.
- **No data** — Check the panel's platform requirements and your current namespace. Restricted environments can hide process or filesystem metadata. Keep existing permissions in place.

</details>

<details>
<summary>🧰 Development and checks</summary>

```sh
make test
go vet ./...
go test -race ./...
make build          # bin/shmate
make build-linux    # bin/shmate-linux-amd64 and bin/shmate-linux-arm64
make package-linux  # Linux tarballs, installer, notices and bin/SHA256SUMS
```

</details>

---

See the [contributor guide](CONTRIBUTING.md) for the code map and checks. The [roadmap](docs/ROADMAP.md) separates implemented behavior from planned work. The [brief](docs/BRIEF.md) and [design specification](DESIGN.md) describe the target experience.

shmate is distributed under the [MIT license](LICENSE). Keep the copyright and permission notice with copies or substantial portions. Linux archives include third-party licenses and notices.
