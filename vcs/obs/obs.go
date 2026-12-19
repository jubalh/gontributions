package obs

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jubalh/gontributions/util"
	"github.com/jubalh/gontributions/vcs"
)

// ErrNoChangesFileFound is an error used when there is no .changes file
// in an OpenBuildService directory.
var ErrNoChangesFileFound = errors.New("No .changes file found")

// OpenBuildService holds the API URL to the open build service instance and the
// repository name
type OpenBuildService struct {
	Apiurl string
	Repo   string
}

// GetLatestRepo gets the newest version of an OpenBuildService
// repository.
func GetLatestRepo(info OpenBuildService) error {
	var err error
	if util.FileExists(filepath.Join("repos-obs", info.Repo)) {
		err = updateRepo(info)
	} else {
		err = checkoutRepo(info)
	}
	return err
}

// checkoutRepo checks out a new OBS repo.
func checkoutRepo(info OpenBuildService) error {
	cmd := exec.Command("osc", "-A", info.Apiurl, "co", info.Repo)
	cmd.Dir = "repos-obs"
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

	return err
}

// updateRepo gets the latest changes from an existing OBS repo.
// If osc up fails because the repository is backed by git, it falls back to git pull.
func updateRepo(info OpenBuildService) error {
	repoDir := filepath.Join("repos-obs", info.Repo)
	cmd := exec.Command("osc", "up")
	cmd.Dir = repoDir
	cmdOutput := &bytes.Buffer{}
	cmdErr := &bytes.Buffer{}
	cmd.Stdout = cmdOutput
	cmd.Stderr = cmdErr
	err := cmd.Run()

	if err != nil {
		combinedOutput := cmdErr.String() + "\n" + cmdOutput.String()
		if strings.Contains(combinedOutput, "not supported with git") || util.FileExists(filepath.Join(repoDir, ".git")) {
			gitCmd := exec.Command("git",
				"-c", "http.lowSpeedLimit=1000",
				"-c", "http.lowSpeedTime=30",
				"pull",
			)
			gitCmd.Dir = repoDir
			gitCmd.Env = append(os.Environ(),
				"GIT_TERMINAL_PROMPT=0",
				"GIT_SSH_COMMAND=ssh -o BatchMode=yes -o ConnectTimeout=30 -o ServerAliveInterval=15 -o ServerAliveCountMax=3",
			)
			gitOutput := &bytes.Buffer{}
			gitErr := &bytes.Buffer{}
			gitCmd.Stdout = gitOutput
			gitCmd.Stderr = gitErr
			if gitPullErr := gitCmd.Run(); gitPullErr == nil {
				return nil
			} else {
				cerr := &util.RepoError{}
				cerr.Update = true
				cerr.Err = util.FormatCmdError(gitPullErr, gitErr.String())
				return cerr
			}
		}

		cerr := &util.RepoError{}
		cerr.Update = true
		cerr.Err = util.FormatCmdError(err, cmdErr.String())
		return cerr
	}

	return nil
}

// CountCommits returns the number of commits in the OpenBuildService
// repository saved at path for email.
// It returns ErrNoChangesFileFound error in case it couldnt locate any
// .changes file And forwards other errors that might occur.
func CountCommits(path string, email string) (stats vcs.Stats, err error) {
	var changesFiles []string

	//search for a file ending in '.changes'
	err = filepath.Walk(path, func(path string, info os.FileInfo, err error) error {
		if info.IsDir() && info.Name() == ".osc" {
			return filepath.SkipDir
		}

		if strings.HasSuffix(path, ".changes") {
			changesFiles = append(changesFiles, path)
		}
		return err
	})

	if err != nil && err != filepath.SkipDir {
		return
	}

	if len(changesFiles) == 0 {
		err = ErrNoChangesFileFound //TODO: can we add the filename here?
		return
	}

	// Read every .changes file
	for i := 0; i < len(changesFiles); i++ {
		changesFile := changesFiles[i]

		var changes []byte
		changes, err = os.ReadFile(changesFile)
		if err != nil {
			return
		}

		lines := strings.Split(string(changes), "\n")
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
	}

	return stats, nil
}
