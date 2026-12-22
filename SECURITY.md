# Security

## Reporting a problem

Please keep vulnerability details, terminal recordings and server information out of public issues, pull requests and discussions.

Use **Report a vulnerability** on the [repository Security page](https://github.com/slymanmrcan/shmate/security) if available. If the button is missing, [request a private contact](https://github.com/slymanmrcan/shmate/issues/new) with only the title **Private reporting channel requested**. Wait for a private channel before sharing technical details.

In private, include the affected commit or build, OS and architecture, terminal and shell, expected behavior, observed impact and minimal steps using synthetic data. Omit secrets, keys, real hostnames, addresses, account names and business data. Fixes target the current main branch.

## Operating boundaries

- Run shmate as your normal user. Plain `shmate` starts a real interactive login shell, inherits the environment and loads shell startup files. It provides no isolation for commands, pasted input or child processes. Only use a trusted shell and startup configuration.
- Starting in v0.2.0, `--safe` and `--production` do not start a shell or allocate a PTY. They display data accessible to your account and ignore pasted input. The PROD label is selected manually. These options do not restrict access outside shmate. The v0.1.0 release ignores these flags and starts a shell.
- The file list reads metadata. In interactive mode, pressing Enter on a regular file in Files requests a preview of up to 64 KiB. The preview can display credentials and other sensitive text. It rejects symlinks and special files, verifies the opened file against the listing and replaces terminal controls. Both `--safe` and `--production` disable previews.
- The panels use the current account's permissions. The command reference never submits input. Ports inspects Linux socket tables and visible process descriptors or runs `/usr/sbin/lsof` on macOS, including in read-only modes. It does not connect to the listed ports or read process arguments. Process names can be chosen by the program. A partial or missing result is inconclusive.
- shmate does not manage SSH connections or store credentials. Session logging is off by default. Leave `TEA_TRACE` unset because it can log terminal input and output to a local file. Your shell history, programs, terminal, scrollback, SSH host and any external logging remain subject to their own settings. Treat screenshots and copied output as sensitive.
- Normal startup, panels and `--version` make no update requests. Only the standalone `shmate update` command contacts the GitHub releases API and downloads release files over HTTPS. It verifies the archive against the same release’s `SHA256SUMS` and checks the Go executable’s identity, version and platform before replacing it. This relies on the GitHub release publisher. Checksums alone do not authenticate a publisher. Use `install.sh --from-dir` with trusted files for offline installs. Online installation, shell startup files and commands you run may independently use the network.
- SSH auto-start is opt-in. Only `--enable-ssh` and `--disable-ssh` edit the current account’s login profile. The hook launches the interactive mode, which can run commands. It never edits sshd settings, keys or the account's login shell. Use a stable executable location you trust and keep a second connection open while testing. Use `SHMATE_DISABLE=1` to bypass the hook. This setting is a convenience, not an access control.
- Profile edits use a same-directory replacement and preserve permissions. Symlinks, hard links, profiles owned by other users, group/other writable files, edited hook blocks and files over 1 MiB are refused. Replacement can affect extended attributes or ACLs. If your profile relies on those, manage startup manually. Keep the marked block intact so `--disable-ssh` can remove it without affecting your other settings.
- Try a new build in a separate session with a non-critical workload. Closing interactive shmate hangs up its shell. Exit confirmation applies to shmate’s quit shortcut only. Keep an independent connection available when operating a remote host.
- Obtain the code through a trusted source. Verify the checksum before unpacking an archive, and keep the accompanying license and third-party notices when redistributing it.
