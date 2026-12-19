package git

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

// Git is the type to work with git repos.
type Git struct {
	workingDirectory string
}

// NewGit creates the directory in which we will download the repos.
func NewGit() Git {
	return Git{workingDirectory: "repos-git"}
}

// GetWD returns the working directory.
func (g Git) GetWD() string {
	return g.workingDirectory
}

// CloneRepo takes an url and the directory where it should be cloned to
// in then checks out the directory there in a folder with the same name as
// the last part as the URL
func (g Git) CloneRepo(url string, wd string) error {
	local := util.LocalRepoName(url)

	cmd := exec.Command("git",
		"-c", "http.lowSpeedLimit=1000",
		"-c", "http.lowSpeedTime=30",
		"clone", url, local,
	)
	cmd.Dir = wd
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_SSH_COMMAND=ssh -o BatchMode=yes -o ConnectTimeout=30 -o ServerAliveInterval=15 -o ServerAliveCountMax=3",
	)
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
func (g Git) UpdateRepo(url string, wd string) error {
	local := util.LocalRepoName(url)

	cmd := exec.Command("git",
		"-c", "http.lowSpeedLimit=1000",
		"-c", "http.lowSpeedTime=30",
		"pull",
	)
	cmd.Dir = filepath.Join(wd, local)
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_SSH_COMMAND=ssh -o BatchMode=yes -o ConnectTimeout=30 -o ServerAliveInterval=15 -o ServerAliveCountMax=3",
	)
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
// the git repository at url.
func (g Git) Count(path string, email string) (stats vcs.Stats, err error) {
	authorSwitch := "--author=" + email
	cmd := exec.Command("git", "log", "--pretty=tformat:%as", authorSwitch)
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
