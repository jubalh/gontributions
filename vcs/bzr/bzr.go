package bzr

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/jubalh/gontributions/util"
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

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, "bzr", "branch", url, local)
	cmd.Dir = wd
	cmd.Env = append(os.Environ(), "BZR_SSH=ssh -o BatchMode=yes")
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

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, "bzr", "pull")
	cmd.Dir = filepath.Join(wd, local)
	cmd.Env = append(os.Environ(), "BZR_SSH=ssh -o BatchMode=yes")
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
func (b Bzr) Count(path string, email string) (count int, err error) {
	authorSwitch := "--match-author=" + email
	cmd := exec.Command("bzr", "log", "--short", authorSwitch)
	cmd.Dir = path
	cmdOutput := &bytes.Buffer{}
	cmd.Stdout = cmdOutput
	err = cmd.Run()
	if err != nil {
		return
	}

	count = strings.Count((string(cmdOutput.Bytes())), "\n")
	return
}
