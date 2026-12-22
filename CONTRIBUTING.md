# Contributing to shmate

For bugs, provide a short reproduction with the commit, OS, architecture, Go version, shell, terminal size, local or SSH context and the keys you pressed. Use example paths and anonymized output. For sensitive reports follow [SECURITY.md](SECURITY.md).

## Build and test

Use Go 1.26.0 or newer and Make. The shell tests start a real PTY with `/bin/sh`. The socket test opens an ephemeral loopback listener and closes it when the test finishes. Use a development machine or an isolated test environment.

```sh
gofmt -l cmd internal
go mod tidy -diff
go mod verify
go vet ./...
make test
go test -race ./...
make build
make package
```

The formatting check should print no filenames. The race detector requires a supported host with a C compiler. Linux and macOS packages use `CGO_ENABLED=0`. They include a copy of the [MIT license](LICENSE), the project guides and the license notices for linked modules. To verify the archives run `(cd bin && sha256sum -c SHA256SUMS)` on Linux or `(cd bin && shasum -a 256 -c SHA256SUMS)` on macOS.

Run `sh scripts/test-install.sh bin` after packaging to check offline installation, PATH hints, updates and rejected checksums. The tests use a temporary home and simulate release downloads. The Go updater test builds a small local Git fixture and uses simulated GitHub responses.

Use stable tags of the form `vMAJOR.MINOR.PATCH`. Build from a clean tagged checkout with Git metadata available. The CLI reads the version from Go build information. Tag CI checks that the packaged `shmate --version` matches the tag. The updater rejects an executable with a different module version or target platform.

For the SSH test, use a disposable Linux environment with Bash, tmux, less, an OpenSSH client and `/usr/sbin/sshd`. Run `sh scripts/test-ssh.sh bin/shmate` in the checkout after `make build` as a regular user with a login-enabled account. The test starts a loopback-only SSH server with temporary keys in a private directory under your home. It does not use your SSH agent or modify your SSH settings.

Pushing a `v*` tag runs CI on Linux and macOS. After both jobs pass, download the tag run’s `shmate-packages` artifact and verify it with `sha256sum -c SHA256SUMS`. Attach the six files inside the artifact to the GitHub release. Publication is a separate step.

After publishing, update the version and four archive checksums in `Formula/shmate.rb`. Keep the install examples in both READMEs and the version, metadata and install links in `docs/index.html` in sync. GitHub Pages serves `docs/` from `main`.

## Code map

| Location | Responsibility |
| --- | --- |
| `cmd/shmate` | Terminal checks, nested-session guard, process startup and cleanup |
| `internal/app/config.go`, `config.example.json` | Startup layout, shortcuts and exit settings |
| `internal/app/model.go`, `keys.go` | Bubble Tea state, event handling and keyboard routing |
| `internal/app/shell.go` | PTY lifetime, terminal emulation, resize and output |
| `internal/app/layout.go`, `split.go` | Panel geometry, shortcuts, focus and layout changes |
| `internal/app/panels.go` | Visible panel selection and asynchronous reads |
| `internal/app/directory.go`, `system.go`, `ports.go`, `panels_proc.go`, `panels_darwin.go` | Filesystem, memory and socket snapshots |
| `internal/app/view.go`, `panel_view.go`, `status.go`, `internal/ui` | Terminal composition, panel rows, footer and theme |

Keep filesystem and process reads out of rendering. Use synthetic fixtures for new data sources and cover missing data, permission limits, narrow layouts and unexpected input. Panel navigation must never send text to the shell. Preserve a single PTY across layout changes.

## Before opening a pull request

Describe the behavior, why it changes and which checks you ran. For terminal changes, include the relevant [manual checks](docs/ROADMAP.md) and record the OS, CPU architecture and shell. Separate runtime observations from cross-compilation. Keep generated binaries, private logs and local environment files out of commits.
