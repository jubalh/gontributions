package hg

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jubalh/gontributions/util"
	"github.com/jubalh/gontributions/vcs"
)

// Hg is the type to work with mercurial repos.
type Hg struct {
	workingDirectory string
}

// NewHg creates the directory in which we will download the repos.
func NewHg() *Hg {
	return &Hg{workingDirectory: "repos-hg"}
}

// GetWD returns the working directory.
func (h Hg) GetWD() string {
	return h.workingDirectory
}

// CloneRepo takes an url and the directory where it should be cloned to
// in then checks out the directory there in a folder with the same name as
// the last part as the URL
func (h Hg) CloneRepo(url string, wd string) error {
	local := util.LocalRepoName(url)

	cmd := exec.Command("hg", "--noninteractive", "clone", url, local)
	cmd.Dir = wd
	cmd.Env = append(os.Environ(), "HGPLAIN=1")
	cmdOutput := &bytes.Buffer{}
	cmdErr := &bytes.Buffer{}
	cmd.Stdout = cmdOutput
	cmd.Stderr = cmdErr
	err := cmd.Run()

	if err != nil {
		cerr := &util.RepoError{}
		cerr.Clone = true
		cerr.Err = util.FormatCmdError(err, cmdErr.String())
		return cerr
	}

	return nil
}

// UpdateRepo takes an URL and a working directory
func (h Hg) UpdateRepo(url string, wd string) error {
	local := util.LocalRepoName(url)

	// we need a 'hg pull -u' for 'hg pull' and 'hg update' here
	cmd := exec.Command("hg", "--noninteractive", "pull", "-u")
	cmd.Dir = filepath.Join(wd, local)
	cmd.Env = append(os.Environ(), "HGPLAIN=1")
	cmdOutput := &bytes.Buffer{}
	cmdErr := &bytes.Buffer{}
	cmd.Stdout = cmdOutput
	cmd.Stderr = cmdErr
	err := cmd.Run()

	if err != nil {
		cerr := &util.RepoError{}
		cerr.Clone = true
		cerr.Err = util.FormatCmdError(err, cmdErr.String())
		return cerr
	}

	return nil
}

// Count returns how often email occurs in the log for
// the hg repository at url.
func (h Hg) Count(path string, email string) (stats vcs.Stats, err error) {
	cmd := exec.Command("hg", "log", "--template", "{date|isodate}\n", "-u", email)
	cmd.Dir = path
	cmdOutput := &bytes.Buffer{}
	cmd.Stdout = cmdOutput
	err = cmd.Run()
	if err != nil {
		return
	}

	trimmed := strings.TrimSpace(cmdOutput.String())
	if trimmed == "" {
		return stats, nil
	}

	lines := strings.Split(trimmed, "\n")
	stats.Count = len(lines)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if len(line) >= 4 {
			if y, err := strconv.Atoi(line[:4]); err == nil && y > 1970 && y < 2100 {
				if stats.FirstYear == 0 || y < stats.FirstYear {
					stats.FirstYear = y
				}
				if stats.LastYear == 0 || y > stats.LastYear {
					stats.LastYear = y
				}
			}
		}
	}

	return stats, nil
}
