package debian

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jubalh/gontributions/util"
	"github.com/jubalh/gontributions/vcs"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestChangelogDownload(t *testing.T) {
	// CloneRepo and UpdateRepo use a client with the default transport.
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })

	body := "first changelog\n"
	status := http.StatusOK
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet || req.URL.Host != "metadata.ftp-master.debian.org" ||
			req.URL.Path != "/changelogs/main/n/nudoku/testing_changelog" {
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
		}
		return &http.Response{
			StatusCode: status,
			Status:     http.StatusText(status),
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	})

	dir := t.TempDir()
	d := NewDebian()
	checkFile := func(want string) {
		t.Helper()
		got, err := os.ReadFile(filepath.Join(dir, "nudoku"))
		if err != nil || string(got) != want {
			t.Fatalf("changelog = %q, %v; want %q", got, err, want)
		}
	}
	if err := d.CloneRepo("nudoku", dir); err != nil {
		t.Fatal(err)
	}
	checkFile(body)

	body = "updated\n"
	if err := d.UpdateRepo("nudoku", dir); err != nil {
		t.Fatal(err)
	}
	checkFile(body)

	status = http.StatusNotFound
	body = "not found"
	err := d.UpdateRepo("nudoku", dir)
	var repoErr *util.RepoError
	if !errors.As(err, &repoErr) {
		t.Fatalf("expected a repository error, got %v", err)
	}
	checkFile("updated\n")
}

func TestCount(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nudoku")
	log := ` -- A <a@example.org>  Tue, 02 Jan 2024 10:00:00 +0000
 -- B <b@example.org>  Fri, 01 Jan 2010 10:00:00 +0000
 -- A <a@example.org>  Mon, 01 Jan 2018 10:00:00 +0000
 -- A <a@example.org>  Fri, 01 Jan 2021 10:00:00 +0000
`
	if err := os.WriteFile(path, []byte(log), 0600); err != nil {
		t.Fatal(err)
	}
	d := NewDebian()
	for email, want := range map[string]vcs.Stats{
		"a@example.org": {Count: 3, FirstYear: 2018, LastYear: 2024},
		"b@example.org": {Count: 1, FirstYear: 2010, LastYear: 2010},
		"c@example.org": {},
	} {
		got, err := d.Count(path, email)
		if err != nil || got != want {
			t.Errorf("Count(%s) = %+v, %v; want %+v", email, got, err, want)
		}
	}
	if _, err := d.Count(path+".missing", "a@example.org"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected missing changelog error, got %v", err)
	}
}
