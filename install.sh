#!/bin/sh
set -eu

usage() {
    cat <<'HELP'
Usage: sh install.sh [--from-dir DIR | --release [TAG]]

  No arguments    Build from this checkout with Go (Linux or macOS).
  --from-dir DIR  Install a local archive verified against DIR/SHA256SUMS.
  --release [TAG] Download a Linux or macOS release from GitHub (default: latest).
  -h, --help      Show this help.

Set SHMATE_INSTALL_DIR to an absolute path to override $HOME/.local/bin.
Reinstalling replaces the shmate executable. Shell profiles are left alone.
HELP
}

fail() {
    printf 'shmate: %s\n' "$*" >&2
    exit 1
}

download() {
    curl -q --fail --silent --show-error --location --proto '=https' --proto-redir '=https' \
        --connect-timeout 15 --max-time 120 --output "$stage/$1" "$base/$1" ||
        fail "Could not download $1. Check the release tag and assets, or build from a checkout."
}

install_archive() {
    case $(uname -s) in
        Linux) os=linux ;;
        Darwin) os=darwin ;;
        *) fail "Prebuilt packages require Linux or macOS." ;;
    esac
    case $(uname -m) in
        x86_64|amd64) arch=amd64 ;;
        aarch64|arm64) arch=arm64 ;;
        *) fail "Unsupported architecture: $(uname -m)" ;;
    esac
    name=shmate-$os-$arch
    archive=$name.tar.gz

    if [ "$1" = --from-dir ]; then
        # Verify and extract the same private copy, even if the source changes.
        cp -- "$2/SHA256SUMS" "$2/$archive" "$stage/"
    else
        base=https://github.com/slymanmrcan/shmate/releases
        tag=${2-latest}
        case $tag in
            latest) base=$base/latest/download ;;
            *[!a-zA-Z0-9._+-]*) fail "Invalid release tag" ;;
            v[0-9]*) base=$base/download/$tag ;;
            *) fail "Expected a release tag starting with v or latest" ;;
        esac
        download SHA256SUMS
        download "$archive"
    fi

    # Never pass arbitrary filenames from a downloaded manifest to sha256sum.
    expected=$(awk -v file="$archive" 'NF == 2 && $2 == file {print $1}' "$stage/SHA256SUMS")
    if command -v sha256sum >/dev/null 2>&1; then
        actual=$(sha256sum < "$stage/$archive")
    else
        actual=$(shasum -a 256 < "$stage/$archive")
    fi
    [ -n "$expected" ] && [ "$expected" = "${actual%% *}" ] || fail "SHA-256 verification failed for $archive"

    # Only stream the named binary. Do not unpack archive paths on the host.
    tar -xOzf "$stage/$archive" "$name/shmate" > "$stage/shmate"
}

path_hint() {
    # Print a command the user can opt into. stdin may be the installer itself.
    login_shell=${SHELL-}
    case ${login_shell##*/} in
        bash)
            # A Bash login reads only the first readable profile.
            profile='~/.profile'
            if [ -r "$HOME/.bash_profile" ]; then
                profile='~/.bash_profile'
            elif [ -r "$HOME/.bash_login" ]; then
                profile='~/.bash_login'
            fi
            ;;
        zsh)
            profile='~/.zshrc'
            if [ -n "${ZDOTDIR-}" ]; then profile='"$ZDOTDIR/.zshrc"'; fi
            ;;
        sh|dash) profile='~/.profile' ;;
        *) printf '%s\n' 'For future logins, add ~/.local/bin to PATH in your shell settings.'; return ;;
    esac
    line='export PATH="$HOME/.local/bin:$PATH"'
    printf '%s\n' 'For this session only, run' "  $line" \
        'Want shmate on future SSH logins?' \
        '  In a new SSH session, run: command -v shmate' \
        '  If it prints nothing, run this once and reconnect:' \
        "  printf '\n%s\n' '$line' >> $profile"
}

main() {
    case ${1-} in
        -h|--help) usage; return ;;
        --from-dir) [ "$#" -eq 2 ] && [ -n "$2" ] || fail "Expected --from-dir DIR" ;;
        --release) [ "$#" -le 2 ] || fail "Expected --release [TAG]" ;;
        '') [ "$#" -eq 0 ] || fail "Unexpected empty argument" ;;
        *) usage >&2; exit 2 ;;
    esac

    dest=${SHMATE_INSTALL_DIR:-${HOME:?Set HOME or SHMATE_INSTALL_DIR}/.local/bin}
    case $dest in
        /*) ;;
        *) fail "SHMATE_INSTALL_DIR must be an absolute path" ;;
    esac
    target=$dest/shmate
    if [ -L "$target" ] || { [ -e "$target" ] && [ ! -f "$target" ]; }; then
        fail "Refusing to replace a symlink or special file at $target"
    fi
    # Newly created install directories must also be safe for in-place updates.
    (umask 077 && mkdir -p "$dest")
    stage=$(mktemp -d "$dest/.shmate.XXXXXXXX")
    trap 'rm -rf "$stage"' EXIT
    trap 'exit 1' HUP INT TERM

    if [ "$#" -eq 0 ]; then
        src=$(CDPATH= cd "$(dirname "$0")" && pwd)
        [ -f "$src/cmd/shmate/main.go" ] && [ -f "$src/go.mod" ] ||
            fail "Source checkout missing. Use --from-dir DIR or --release [TAG]."
        command -v go >/dev/null 2>&1 || fail "Building from source requires Go 1.26.0 or newer."
        (cd "$src" && GOWORK=off go build -mod=readonly -trimpath -o "$stage/shmate" ./cmd/shmate)
    else
        install_archive "$@"
    fi

    [ -s "$stage/shmate" ] || fail "Missing or empty shmate executable"
    chmod 755 "$stage/shmate"
    mv -f "$stage/shmate" "$target"
    printf 'Installed %s\n' "$target"
    case :${PATH-}: in
        *:"$dest":*) printf '%s\n' 'Run shmate in an interactive terminal.' \
            'After reconnecting, check your PATH with: command -v shmate' ;;
        *)
            if [ "$dest" = "${HOME-}/.local/bin" ]; then
                printf '%s\n' 'This user-only installation needs no sudo.'
                path_hint
            else
                printf 'Add this directory to PATH in your shell profile: %s\n' "$dest"
            fi
            printf '%s\n' 'No shell profile was changed.'
            ;;
    esac
}

main "$@"
