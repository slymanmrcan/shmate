package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"golang.org/x/mod/semver"
)

const (
	latestURL   = "https://api.github.com/repos/slymanmrcan/shmate/releases/latest"
	releasesURL = "https://github.com/slymanmrcan/shmate/releases/download/"
)

// Go records the module version for both tagged checkouts and go install @version.
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && semver.IsValid(info.Main.Version) {
		return info.Main.Version
	}
	return "dev"
}

func update() error {
	path, err := os.Executable()
	if err != nil {
		return err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	client := &http.Client{
		Timeout: 2 * time.Minute,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if req.URL.Scheme != "https" || len(via) >= 10 {
				return errors.New("refusing insecure or excessive release redirects")
			}
			return nil
		},
	}
	return updateExecutable(client, path, version())
}

func updateExecutable(client *http.Client, path, current string) error {
	if strings.Contains(path, "/Cellar/shmate/") {
		return errors.New("use brew upgrade slymanmrcan/shmate/shmate for this Homebrew installation")
	}
	dir, err := os.Stat(filepath.Dir(path))
	if err != nil {
		return err
	}
	if dir.Mode().Perm()&0022 != 0 {
		return errors.New("refusing to update in a directory writable by group or others")
	}
	original, err := os.Lstat(path)
	if err != nil {
		return err
	}
	stat := original.Sys().(*syscall.Stat_t)
	if filepath.Base(path) != "shmate" || !original.Mode().IsRegular() || stat.Nlink != 1 ||
		int(stat.Uid) != os.Geteuid() || original.Mode().Perm()&0022 != 0 {
		return errors.New("update requires a regular shmate executable owned by this user without links or group/other write access")
	}

	data, err := download(client, latestURL, 1<<20)
	if err != nil {
		return fmt.Errorf("check latest release: %w", err)
	}
	var release struct {
		Tag        string `json:"tag_name"`
		Draft      bool
		Prerelease bool
	}
	if err := json.Unmarshal(data, &release); err != nil {
		return fmt.Errorf("invalid release metadata: %w", err)
	}
	tag := release.Tag
	if release.Draft || release.Prerelease || tag == "" || semver.Canonical(tag) != tag || semver.Prerelease(tag) != "" {
		return errors.New("expected a stable GitHub release tagged vMAJOR.MINOR.PATCH")
	}
	// Older releases do not understand 'update'. Never replace a development
	// build with one of them, even when Go has no VCS metadata.
	if semver.Compare(tag, "v1.0.0") <= 0 || semver.Compare(tag, current) <= 0 {
		fmt.Printf("No update available (installed %s, latest %s).\n", current, tag)
		return nil
	}

	// Pin both requests to the same tag even if another release appears.
	base := releasesURL + tag + "/"
	name := "shmate-" + runtime.GOOS + "-" + runtime.GOARCH
	archive := name + ".tar.gz"
	sums, err := download(client, base+"SHA256SUMS", 64<<10)
	if err != nil {
		return fmt.Errorf("download checksums: %w", err)
	}
	var expected string
	for line := range strings.SplitSeq(string(sums), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == archive {
			if expected != "" {
				return fmt.Errorf("duplicate checksum for %s", archive)
			}
			expected = fields[0]
		}
	}
	if len(expected) != sha256.Size*2 {
		return fmt.Errorf("missing or invalid checksum for %s", archive)
	}
	data, err = download(client, base+archive, 32<<20)
	if err != nil {
		return fmt.Errorf("download %s: %w", archive, err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != expected {
		return fmt.Errorf("SHA-256 verification failed for %s", archive)
	}
	if err := installUpdate(path, original, data, name+"/shmate", tag); err != nil {
		return err
	}
	fmt.Printf("Updated shmate from %s to %s. Start a new session to use it.\n", current, tag)
	return nil
}

func download(client *http.Client, url string, limit int64) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub returned HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if int64(len(data)) > limit {
		return nil, errors.New("release download exceeds size limit")
	}
	return data, err
}

// Only stream the named executable. Archive paths never become filesystem paths.
func installUpdate(path string, original os.FileInfo, data []byte, member, tag string) error {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer gz.Close()
	limited := &io.LimitedReader{R: gz, N: 64 << 20}
	tr := tar.NewReader(limited)
	f, err := os.CreateTemp(filepath.Dir(path), ".shmate-update-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	found := false
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if h.Name != member {
			continue
		}
		if found || h.Typeflag != tar.TypeReg || h.Size <= 0 || h.Size > 32<<20 {
			return errors.New("invalid executable in release archive")
		}
		found = true
		if _, err := io.Copy(f, tr); err != nil {
			return err
		}
	}
	if !found {
		return errors.New("missing executable in release archive")
	}
	// Read through the gzip trailer to catch a truncated or oversized archive.
	if _, err := io.Copy(io.Discard, limited); err != nil {
		return err
	}
	if limited.N == 0 {
		return errors.New("uncompressed archive exceeds size limit")
	}
	// Inspect the candidate without executing it.
	info, err := buildinfo.Read(f)
	if err != nil || info.Path != "github.com/slymanmrcan/shmate/cmd/shmate" || info.Main.Version != tag {
		return errors.New("release executable does not match the requested shmate version")
	}
	var goos, arch string
	for _, setting := range info.Settings {
		switch setting.Key {
		case "GOOS":
			goos = setting.Value
		case "GOARCH":
			arch = setting.Value
		}
	}
	if goos != runtime.GOOS || arch != runtime.GOARCH {
		return errors.New("release executable targets a different platform")
	}
	if err := f.Chmod(original.Mode().Perm()); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	now, err := os.Lstat(path)
	if err != nil || !os.SameFile(original, now) || now.Mode() != original.Mode() {
		return errors.New("shmate changed during update, retry")
	}
	return os.Rename(f.Name(), path)
}
