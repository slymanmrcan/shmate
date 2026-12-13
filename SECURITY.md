# Security

## Reporting a problem

Please keep vulnerability details, terminal recordings and server information out of public issues, pull requests and discussions.

Use **Report a vulnerability** on the [repository Security page](https://github.com/slymanmrcan/shmate/security) if available. If the button is missing, [request a private contact](https://github.com/slymanmrcan/shmate/issues/new) with only the title **Private reporting channel requested**. Wait for a private channel before sharing technical details.

In private, include the affected commit or build, OS and architecture, terminal and shell, expected behavior, observed impact and minimal steps using synthetic data. Omit secrets, keys, real hostnames, addresses, account names and business data. This project is in preview. Fixes target the current main branch.

## Operating boundaries

- Run shmate as your normal user. Plain `shmate` starts a real interactive login shell, inherits the environment and loads shell startup files. It provides no isolation for commands, pasted input or child processes. Only use a trusted shell and startup configuration.
- Starting in v0.2.0, `--safe` and `--production` do not start a shell or allocate a PTY. They display data accessible to your account and ignore pasted input. The PROD label is selected manually. These options do not restrict access outside shmate. The v0.1.0 release ignores these flags and starts a shell.
- The panels display local information with current account permissions. The file list reads metadata. The command reference never submits input. Ports reads Linux socket tables or runs `/usr/sbin/lsof` on macOS, including in read-only modes. It does not connect to the listed ports. A partial or missing result is inconclusive.
- shmate does not manage SSH connections, store credentials or record a session log. Your shell history, programs, terminal, scrollback, SSH host and any external logging remain subject to their own settings. Treat screenshots and copied output as sensitive.
- Try a new build in a separate session with a non-critical workload. Closing interactive shmate hangs up its shell. Exit confirmation applies to shmate’s quit shortcut only. Keep an independent connection available when operating a remote host.
- Obtain the code through a trusted source. Verify the checksum before unpacking an archive, and keep the accompanying license and third-party notices when redistributing it.
