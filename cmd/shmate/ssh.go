package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode"
)

const (
	sshBegin     = "# >>> shmate SSH >>>"
	sshEnd       = "# <<< shmate SSH <<<"
	sshCreated   = "# Profile created by shmate\n"
	profileLimit = 1 << 20
)

func configureSSH(enable bool) error {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return errors.New("SSH setup requires an absolute HOME")
	}
	shell := filepath.Base(os.Getenv("SHELL"))
	var profiles []string
	switch shell {
	case "bash":
		// Bash reads only the first available login profile. Never shadow
		// an existing .profile by creating a higher-priority file.
		profiles = []string{".bash_profile", ".bash_login", ".profile"}
	case "zsh":
		if dir, set := os.LookupEnv("ZDOTDIR"); set {
			if !filepath.IsAbs(dir) {
				return errors.New("SSH setup requires an absolute ZDOTDIR")
			}
			home = dir
		}
		profiles = []string{".zlogin"}
	default:
		return errors.New("SSH setup supports Bash and Zsh only (check SHELL)")
	}

	var binary string
	if enable {
		binary, err = os.Executable()
		if err != nil || !filepath.IsAbs(binary) || strings.IndexFunc(binary, unicode.IsControl) >= 0 ||
			strings.Contains(binary, sshBegin) || strings.Contains(binary, sshEnd) {
			return errors.New("cannot determine a usable absolute shmate path")
		}
	}
	for i, name := range profiles {
		path := filepath.Join(home, name)
		old, meta, err := readProfile(path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if meta == nil && (!enable || i < len(profiles)-1) {
			continue
		}
		if !enable && !strings.Contains(old, sshBegin) && !strings.Contains(old, sshEnd) {
			continue
		}
		next, remove, err := editProfile(old, shell, binary, meta == nil)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if old != next {
			if err := saveProfile(path, meta, old, next, remove); err != nil {
				return err
			}
		}
		if enable {
			fmt.Printf("SSH startup enabled in %s\nTest a second login before closing this session. Undo with shmate --disable-ssh.\n", path)
		} else {
			fmt.Printf("SSH startup disabled in %s\n", path)
		}
		return nil
	}
	fmt.Println("SSH startup is already disabled.")
	return nil
}

// The parent login shell remains available if shmate exits or fails.
// SHMATE_ACTIVE is already exported by shmate to its child login shell.
func sshBlock(shell, quoted string, created bool) string {
	login := `[ -n "${BASH_VERSION-}" ] && shopt -q login_shell && [ -z "${BASH_EXECUTION_STRING-}" ]`
	if shell == "zsh" {
		login = `[[ -o login ]] && [ -z "${ZSH_EXECUTION_STRING-}" ]`
	}
	header := "\n" + sshBegin + "\n"
	if created {
		header += sshCreated
	}
	return header + fmt.Sprintf(`case $- in
  *i*)
    if [ -n "${SSH_CONNECTION-}" ] && [ -n "${SSH_TTY-}" ] &&
       [ -t 0 ] && [ -t 1 ] && [ -z "${SSH_ORIGINAL_COMMAND-}" ] &&
       [ -z "${SHMATE_ACTIVE-}" ] && [ -z "${SHMATE_DISABLE-}" ] &&
       %[1]s &&
       [ -x %[2]s ]; then
      %[2]s || printf 'shmate failed to start. Continuing in the login shell.\n' >&2
    fi
    ;;
esac
`, login, quoted) + sshEnd + "\n"
}

// Replace only an intact generated block, even if the binary has moved.
// The leading newline belongs to the block, preserving files without a final LF.
func editProfile(old, shell, binary string, created bool) (string, bool, error) {
	before, after := old, ""
	if strings.Contains(old, sshBegin) || strings.Contains(old, sshEnd) {
		invalid := errors.New("ambiguous or edited shmate SSH block, profile left unchanged")
		if strings.Count(old, sshBegin) != 1 || strings.Count(old, sshEnd) != 1 {
			return "", false, invalid
		}
		var body string
		var ok bool
		before, body, ok = strings.Cut(old, "\n"+sshBegin+"\n")
		if !ok {
			return "", false, invalid
		}
		body, after, ok = strings.Cut(body, sshEnd+"\n")
		if !ok {
			return "", false, invalid
		}
		created = strings.HasPrefix(body, sshCreated)
		_, line, _ := strings.Cut(body, "\n       [ -x ")
		line, _, _ = strings.Cut(line, "\n")
		quoted, ok := strings.CutSuffix(line, " ]; then")
		if !ok || old != before+sshBlock(shell, quoted, created)+after {
			return "", false, invalid
		}
	}
	if binary == "" {
		if before != "" && after != "" && !strings.HasSuffix(before, "\n") {
			before += "\n"
		}
		return before + after, created && before == "" && after == "", nil
	}
	quoted := "'" + strings.ReplaceAll(binary, "'", "'\\''") + "'"
	return before + sshBlock(shell, quoted, created) + after, false, nil
}

func readProfile(path string) (string, os.FileInfo, error) {
	meta, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	stat := meta.Sys().(*syscall.Stat_t)
	if !meta.Mode().IsRegular() || stat.Nlink != 1 || int(stat.Uid) != os.Geteuid() || meta.Mode().Perm()&0022 != 0 {
		return "", nil, errors.New("expected a regular profile owned by this user, without links or group/other write access")
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	if current, err := f.Stat(); err != nil || !os.SameFile(meta, current) {
		return "", nil, errors.New("profile changed while opening")
	}
	data, err := io.ReadAll(io.LimitReader(f, profileLimit+1))
	if err != nil {
		return "", nil, err
	}
	if len(data) > profileLimit || strings.IndexByte(string(data), 0) >= 0 {
		return "", nil, errors.New("expected a text profile up to 1 MiB")
	}
	return string(data), meta, nil
}

func saveProfile(path string, original os.FileInfo, old, next string, remove bool) error {
	if len(next) > profileLimit {
		return fmt.Errorf("%s would exceed the 1 MiB profile limit", path)
	}
	// Stage in the same directory and recheck the original before replacing it.
	f, err := os.CreateTemp(filepath.Dir(path), ".shmate-profile-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.WriteString(next); err == nil && original != nil {
		// Preserve the original group before restoring group read access.
		gid := original.Sys().(*syscall.Stat_t).Gid
		if staged, statErr := f.Stat(); statErr != nil {
			err = statErr
		} else if staged.Sys().(*syscall.Stat_t).Gid != gid {
			err = f.Chown(-1, int(gid))
		}
		if err == nil {
			err = f.Chmod(original.Mode().Perm())
		}
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if original == nil {
		// Link fails without overwriting a newly created profile.
		return os.Link(f.Name(), path)
	}
	current, meta, err := readProfile(path)
	if err != nil || meta == nil || !os.SameFile(original, meta) || current != old || meta.Mode() != original.Mode() {
		return fmt.Errorf("%s changed during SSH setup, retry", path)
	}
	if remove {
		return os.Remove(path)
	}
	return os.Rename(f.Name(), path)
}
