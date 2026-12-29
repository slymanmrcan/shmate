#!/bin/sh
# Run as a normal user in a disposable Linux environment with OpenSSH and tmux.
set -eu
[ "$(id -u)" -ne 0 ] || { echo "Run the SSH test as a regular user." >&2; exit 1; }
umask 077
# sshd checks ownership up to the home directory for AuthorizedKeysFile.
work=$(mktemp -d "$HOME/shmate-ssh.XXXXXXXX")
server=
port=$((20000 + $$ % 20000))

mux() { tmux -S "$work/tmux" -f /dev/null "$@"; }
inner() { tmux -S "$work/inner" -f /dev/null "$@"; }
cleanup() {
    inner kill-server 2>/dev/null || :
    mux kill-server 2>/dev/null || :
    if [ -n "$server" ]; then
        kill "$server" 2>/dev/null || :
        wait "$server" || :
    fi
    rm -rf "$work"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM
cp "${1:-bin/shmate}" "$work/shmate"
mkdir "$work/fixture"
printf 'ssh fixture\n' > "$work/fixture/panel-check.txt"

# Only the ephemeral client key can log in. Pin the host key before connecting.
ssh-keygen -q -t ed25519 -N '' -f "$work/host"
ssh-keygen -q -t ed25519 -N '' -f "$work/client"
printf '[127.0.0.1]:%s %s\n' "$port" "$(cat "$work/host.pub")" > "$work/known_hosts"
/usr/sbin/sshd -D -e -f /dev/null -h "$work/host" -p "$port" \
    -o ListenAddress=127.0.0.1 -o PidFile=none \
    -o AllowUsers="$(id -un)" -o AuthenticationMethods=publickey \
    -o AuthorizedKeysFile="${work##*/}/client.pub" -o DisableForwarding=yes 2>"$work/log" &
server=$!

wait_for() {
    for attempt in $(seq 1 100); do
        if mux capture-pane -p 2>/dev/null | grep -Fq -- "$1"; then return; fi
        sleep .1
    done
    echo "Missing from SSH terminal: $1" >&2
    cat "$work/log" >&2
    mux capture-pane -p >&2 || :
    exit 1
}

# A single SSH PTY runs both modes. Check its line discipline after each exit.
cat > "$work/run" <<'RUN'
set -eu
cd "$(dirname "$0")"
export HOME="$PWD" SHELL=/bin/bash
before=$(stty -g)
# Exercise the login hook only in this temporary home. The outer shell must
# still be available when shmate exits and the original TTY must be restored.
./shmate --enable-ssh
printf '%s\n' '[ -n "${SHMATE_ACTIVE-}" ] || echo "Back in login shell"' > "$HOME/after"
cat "$HOME/after" >> "$HOME/.profile"
/bin/bash -il
[ "$(stty -g)" = "$before" ]
./shmate --disable-ssh
cmp "$HOME/.profile" "$HOME/after"
NO_COLOR=1 LC_ALL=C SHELL=/missing ./shmate --production
[ "$(stty -g)" = "$before" ]
echo 'SSH terminal restored'
RUN

for attempt in $(seq 1 50); do
    if grep -q 'Server listening' "$work/log"; then break; fi
    kill -0 "$server" 2>/dev/null || { cat "$work/log" >&2; exit 1; }
    sleep .1
done
mux new-session -d -x 120 -y 36 env TERM=xterm-256color ssh -tt -F /dev/null \
    -o BatchMode=yes -o StrictHostKeyChecking=yes -o UserKnownHostsFile="$work/known_hosts" \
    -o IdentitiesOnly=yes -o IdentityAgent=none -i "$work/client" -p "$port" 127.0.0.1 "sh ${work##*/}/run"
mux set-option remain-on-exit on
wait_for "127.0.0.1:$port"
wait_for "SSH "
wait_for "RAM"
wait_for "/sshd"
mux send-keys 'sleep 1 && cd fixture' Enter
wait_for 'panel-check.txt'
# The new file appears after the Enter refresh, without a directory change.
mux send-keys 'sleep 1 && touch "zz-${SHMATE_ACTIVE}.txt"' Enter
wait_for 'zz-1.txt'
mux send-keys 'printf "kept-%s\n" line'
wait_for 'kept-%s'
mux send-keys C-q
wait_for 'Running jobs may stop'
mux send-keys Escape
wait_for 'Ctrl+Q Quit'
mux send-keys C-g Tab 1 Enter
wait_for 'ssh fixture'
wait_for 'Esc Files'
mux send-keys Escape
wait_for 'Enter Preview'
mux send-keys Escape
wait_for '1 Files'
mux send-keys C-g 4
wait_for 'Available'
mux send-keys C-g 3
wait_for 'PORTS'
mux send-keys Enter
wait_for 'kept-line'
mux send-keys 'stty size' Enter
wait_for '24 84'
mux resize-window -x 79 -y 23
wait_for 'narrow'
wait_for 'Ctrl+Q Quit'
mux send-keys 'stty size' Enter
wait_for '22 79'
mux resize-window -x 120 -y 36
wait_for 'FILES'
mux send-keys 'less panel-check.txt' Enter
wait_for 'ssh fixture'
wait_for 'Ctrl+G q Quit'
mux send-keys q
wait_for 'kept-line'
wait_for 'Ctrl+Q Quit'

# Both a line-oriented foreground job and a nested tmux own direct shortcuts.
mux send-keys 'cat' Enter
wait_for 'Ctrl+G twice'
mux send-keys C-q 'still-in-cat' Enter
wait_for 'still-in-cat'
mux send-keys C-c
wait_for 'Ctrl+Q Quit'
mux send-keys 'tmux -S "$HOME/inner" -f /dev/null new -s nested' Enter
wait_for '[nested]'
inner set-option -g status-left 'window-#I '
inner bind-key -n C-1 display-message 'inner-ctrl-1'
inner bind-key -n C-q display-message 'inner-ctrl-q'
inner bind-key -n C-g display-message 'inner-ctrl-g'
mux send-keys C-b c
wait_for 'window-1'
mux send-keys -l "$(printf '\033[49;5u')"
wait_for 'inner-ctrl-1'
wait_for 'FILES'
mux send-keys C-q
wait_for 'inner-ctrl-q'
mux send-keys C-g C-g
wait_for 'inner-ctrl-g'
mux send-keys C-b d
wait_for 'Ctrl+Q Quit'
inner kill-server

mux send-keys C-g q
wait_for 'Quit shmate and close its shell?'
mux send-keys Escape
wait_for 'Ctrl+Q Quit'
mux send-keys C-q
wait_for 'Quit shmate and close its shell?'
mux send-keys Y
wait_for 'Back in login shell'
mux send-keys 'exit' Enter
wait_for 'PROD'
wait_for 'Read-only. No shell'
wait_for 'REBOOT'
wait_for '+--'
mux send-keys 'touch sentinel' Enter
mux send-keys r q
wait_for 'Quit shmate?'
mux send-keys Y
wait_for 'SSH terminal restored'
[ ! -e "$work/sentinel" ]

# Simulate the three native Ghostty terminals using independent tmux panes.
# Share one authenticated transport and require the login to own its PTY.
login=$(mux new-window -P -F '#{pane_id}' -n native env TERM=xterm-256color \
    ssh -tt -F /dev/null -M -S "$work/control" -o BatchMode=yes \
    -o StrictHostKeyChecking=yes -o UserKnownHostsFile="$work/known_hosts" \
    -o IdentitiesOnly=yes -o IdentityAgent=none -i "$work/client" -p "$port" 127.0.0.1 \
    'exec env SHMATE_DISABLE=1 "$SHELL" -il')
mux send-keys "printf 'native-%s\\n' ready" Enter
wait_for 'native-ready'
mux split-window -h -l 40 -t "$login" env TERM=xterm-256color \
    ssh -tt -F /dev/null -S "$work/control" -o ProxyCommand=false shmate.invalid \
    "exec ${work##*/}/shmate --panel right"
wait_for 'FILES'
wait_for 'RAM'
mux send-keys -t "$login" "cd ${work##*/}/fixture" Enter
wait_for 'panel-check.txt'
mux split-window -v -l 9 -t "$login" env TERM=xterm-256color \
    ssh -tt -F /dev/null -S "$work/control" -o ProxyCommand=false shmate.invalid \
    "exec ${work##*/}/shmate --panel bottom"
wait_for 'PORTS'
wait_for "127.0.0.1:$port"
if mux capture-pane -p -t "$login" | grep -Eq 'FILES|PORTS|panel-check.txt|Ctrl\+G'; then
    echo "Panel text appeared in the SSH shell" >&2
    exit 1
fi
mux send-keys -t "$login" 'exit' Enter
for attempt in $(seq 1 50); do
    [ -S "$work/control" ] || break
    sleep .1
done
[ ! -S "$work/control" ] || { echo "Panels kept the login alive" >&2; exit 1; }
echo 'SSH tests passed'
