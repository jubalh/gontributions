package hg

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

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, "hg", "--noninteractive", "clone", url, local)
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

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// we need a 'hg pull -u' for 'hg pull' and 'hg update' here
	cmd := exec.CommandContext(ctx, "hg", "--noninteractive", "pull", "-u")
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
func (h Hg) Count(path string, email string) (count int, err error) {
	cmd := exec.Command("hg", "log", "--template", "{author}\n", "-u", email)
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
