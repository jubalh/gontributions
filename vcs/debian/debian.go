package debian

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jubalh/gontributions/util"
	"github.com/jubalh/gontributions/vcs"
)

// Debian is the type to work with Debian contributions
type Debian struct {
	workingDirectory string
}

// NewDebian creates the directory in which we will download the changelogs
func NewDebian() Debian {
	return Debian{workingDirectory: "repos-debian"}
}

// GetWD returns the working directory.
func (d Debian) GetWD() string {
	return d.workingDirectory
}

// CloneRepo downloads the changelog via http
func (d Debian) CloneRepo(pkg string, wd string) error {
	url := "http://metadata.ftp-master.debian.org/changelogs/main/" + pkg[0:1] + "/" + pkg + "/testing_changelog"

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		cerr := &util.RepoError{}
		cerr.Clone = true
		cerr.Err = err
		return cerr
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		cerr := &util.RepoError{}
		cerr.Clone = true
		cerr.Err = fmt.Errorf("bad status: %s", resp.Status)
		return cerr
	}

	out, err := os.Create(wd + "/" + pkg)
	if err != nil {
		cerr := &util.RepoError{}
		cerr.Clone = true
		cerr.Err = err
		return cerr
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		cerr := &util.RepoError{}
		cerr.Clone = true
		cerr.Err = err
		return cerr
	}

	return nil
}

// UpdateRepo downloads the changelog again
func (d Debian) UpdateRepo(pkg string, wd string) error {
	return d.CloneRepo(pkg, wd)
}

// Count returns how often email occurs in the log for
// the git repository at url.
func (d Debian) Count(path string, email string) (stats vcs.Stats, err error) {
	f, err := os.ReadFile(path)
	if err != nil {
		return
	}

	lines := strings.Split(string(f), "\n")
	for _, line := range lines {
		if strings.Contains(line, email) {
			stats.Count++
			for _, part := range strings.Fields(line) {
				if len(part) == 4 {
					if y, err := strconv.Atoi(part); err == nil && y >= 1990 && y <= 2100 {
						if stats.FirstYear == 0 || y < stats.FirstYear {
							stats.FirstYear = y
						}
						if stats.LastYear == 0 || y > stats.LastYear {
							stats.LastYear = y
						}
					}
				}
			}
		}
	}
	return stats, nil
}
