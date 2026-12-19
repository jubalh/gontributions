package bzr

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

// Bzr is the type to work with bazaar repos.
type Bzr struct {
	workingDirectory string
}

// NewBzr creates the directory in which we will download the repos.
func NewBzr() Bzr {
	return Bzr{workingDirectory: "repos-bzr"}
}

// GetWD returns the working directory.
func (b Bzr) GetWD() string {
	return b.workingDirectory
}

// CloneRepo takes an url and the directory where it should be cloned to
// in then checks out the directory there in a folder with the same name as
// the last part as the URL
func (b Bzr) CloneRepo(url string, wd string) error {
	local := util.LocalRepoName(url)

	cmd := exec.Command("bzr", "branch", url, local)
	cmd.Dir = wd
	cmd.Env = append(os.Environ(), "BZR_SSH=ssh -o BatchMode=yes -o ConnectTimeout=30 -o ServerAliveInterval=15 -o ServerAliveCountMax=3")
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
func (b Bzr) UpdateRepo(url string, wd string) error {
	local := util.LocalRepoName(url)

	cmd := exec.Command("bzr", "pull")
	cmd.Dir = filepath.Join(wd, local)
	cmd.Env = append(os.Environ(), "BZR_SSH=ssh -o BatchMode=yes -o ConnectTimeout=30 -o ServerAliveInterval=15 -o ServerAliveCountMax=3")
	cmdOutput := &bytes.Buffer{}
	cmdErr := &bytes.Buffer{}
	cmd.Stdout = cmdOutput
	cmd.Stderr = cmdErr
	err := cmd.Run()

	if err != nil {
		cerr := &util.RepoError{}
		cerr.Update = true
		cerr.Err = util.FormatCmdError(err, cmdErr.String())
		return cerr
	}

	return nil
}

// Count returns how often email occurs in the log for
// the Bazaar repository at url.
func (b Bzr) Count(path string, email string) (stats vcs.Stats, err error) {
	authorSwitch := "--match-author=" + email
	cmd := exec.Command("bzr", "log", "--line", authorSwitch)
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
		for _, part := range strings.Fields(line) {
			if len(part) >= 4 && strings.Contains(part, "-") {
				sub := strings.Split(part, "-")[0]
				if y, err := strconv.Atoi(sub); err == nil && y > 1970 && y < 2100 {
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

	return stats, nil
}
