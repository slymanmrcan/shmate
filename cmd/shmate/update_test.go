package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type releaseFiles map[string][]byte

func (files releaseFiles) RoundTrip(req *http.Request) (*http.Response, error) {
	url := req.URL.String()
	data, ok := files[url]
	if !ok || req.Method != http.MethodGet {
		return nil, fmt.Errorf("unexpected request %s", url)
	}
	delete(files, url)
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(data))}, nil
}

func TestOfflineCommands(t *testing.T) {
	previous := http.DefaultTransport
	files := releaseFiles{latestURL: nil}
	http.DefaultTransport = files
	t.Cleanup(func() { http.DefaultTransport = previous })
	t.Setenv("SHMATE_ACTIVE", "1")
	t.Setenv("SHELL", "/missing")
	if err := run("--version"); err != nil || version() == "" {
		t.Fatalf("version unavailable: %v", err)
	}
	for _, args := range [][]string{{"update", "--production"}, {"--safe", "update"}, {"update", "now"}, {"--version", "update"}} {
		if err := run(args...); err == nil {
			t.Fatalf("accepted mixed command %q", args)
		}
	}
	if len(files) != 1 {
		t.Fatal("checked GitHub without an explicit update command")
	}
}

func TestUpdateChecks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "shmate")
	if err := os.WriteFile(path, []byte("old"), 0700); err != nil {
		t.Fatal(err)
	}
	name := "shmate-" + runtime.GOOS + "-" + runtime.GOARCH + ".tar.gz"
	base := releasesURL + "v1.10.0/"
	const metadata = `{"tag_name":"v1.10.0"}`
	sum := fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte("bad archive")), name)
	for _, tc := range []struct {
		name, current, metadata, sums, body, want string
	}{
		{"same", "v1.10.0", metadata, "", "", ""},
		{"older", "v2.0.0", metadata, "", "", ""},
		{"before updater", "dev", `{"tag_name":"v1.0.0"}`, "", "", ""},
		{"offline", "v1.9.0", "", "", "", "check latest release"},
		{"invalid tag", "v1.9.0", `{"tag_name":"v1.10.0/other"}`, "", "", "stable"},
		{"prerelease", "v1.9.0", `{"tag_name":"v1.10.0-rc.1"}`, "", "", "stable"},
		{"draft", "v1.9.0", `{"tag_name":"v1.10.0","draft":true}`, "", "", "stable"},
		{"missing checksum", "v1.9.0", metadata, "other", "", "missing"},
		{"duplicate", "v1.9.0", metadata, sum + sum, "", "duplicate"},
		{"interrupted", "v1.9.0", metadata, sum, "", "download shmate"},
		{"corrupt", "v1.9.0", metadata, sum, "corrupt", "SHA-256"},
		{"invalid gzip", "v1.9.0", metadata, sum, "bad archive", "gzip"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := releaseFiles{}
			for url, text := range map[string]string{latestURL: tc.metadata, base + "SHA256SUMS": tc.sums, base + name: tc.body} {
				if text != "" {
					files[url] = []byte(text)
				}
			}
			err := updateExecutable(&http.Client{Transport: files}, path, tc.current)
			if len(files) != 0 || (err == nil) != (tc.want == "") || err != nil && !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("unused fixtures %d, want %q, got %v", len(files), tc.want, err)
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != "old" {
				t.Fatal("replaced original on failed or unnecessary update")
			}
		})
	}
	if err := os.Link(path, filepath.Join(dir, "other")); err != nil {
		t.Fatal(err)
	}
	if err := updateExecutable(nil, path, "v1.9.0"); err == nil {
		t.Fatal("accepted a hard link")
	}
}

// Build a small tagged Go executable so the test exercises the same build
// metadata as a release, without downloading or executing anything from GitHub.
func TestInstallUpdate(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("building a tagged fixture requires git")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "source")
	if err := os.MkdirAll(filepath.Join(src, "cmd/shmate"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"go.mod":             "module github.com/slymanmrcan/shmate\n\ngo 1.26.0\n",
		"cmd/shmate/main.go": "package main\nfunc main() {}\n",
	} {
		if err := os.WriteFile(filepath.Join(src, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	binary := filepath.Join(dir, "candidate")
	for _, args := range [][]string{
		{"git", "init", "-q"},
		{"git", "add", "."},
		{"git", "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-qm", "fixture"},
		{"git", "tag", "v1.10.0"},
		{"go", "build", "-trimpath", "-ldflags=-s -w", "-o", binary, "./cmd/shmate"},
	} {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = src
		cmd.Env = []string{
			"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "GIT_CONFIG_NOSYSTEM=1",
			"GOWORK=off", "GOPROXY=off", "GOTOOLCHAIN=local", "CGO_ENABLED=0",
			"GOCACHE=" + os.Getenv("GOCACHE"), "TMPDIR=" + os.TempDir(),
		}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", args, err, out)
		}
	}
	want, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	name := "shmate-" + runtime.GOOS + "-" + runtime.GOARCH
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: name + "/shmate", Mode: 0755, Size: int64(len(want))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(want); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "shmate")
	if err := os.WriteFile(path, []byte("old"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, tag := range []string{"v1.11.0", "v1.10.0"} {
		base := releasesURL + tag + "/"
		archive := name + ".tar.gz"
		files := releaseFiles{
			latestURL:           []byte(fmt.Sprintf(`{"tag_name":%q}`, tag)),
			base + "SHA256SUMS": []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(buf.Bytes()), archive)),
			base + archive:      buf.Bytes(),
		}
		err := updateExecutable(&http.Client{Transport: files}, path, "v1.9.0")
		if tag == "v1.11.0" {
			if err == nil || !strings.Contains(err.Error(), "version") {
				t.Fatalf("expected version mismatch, got %v", err)
			}
			if b, err := os.ReadFile(path); err != nil || string(b) != "old" {
				t.Fatal("installed a mismatched version")
			}
		} else if err != nil {
			t.Fatal(err)
		}
		if staged, err := filepath.Glob(filepath.Join(dir, ".shmate-update-*")); err != nil || len(staged) > 0 {
			t.Fatal("left staged files")
		}
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, want) {
		t.Fatal("incorrect installed binary")
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0700 {
		t.Fatal("lost executable permissions")
	}
}
