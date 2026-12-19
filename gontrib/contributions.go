package gontrib

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/jubalh/gontributions/util"
	"github.com/jubalh/gontributions/vcs"
	"github.com/jubalh/gontributions/vcs/debian"
	"github.com/jubalh/gontributions/vcs/git"
	"github.com/jubalh/gontributions/vcs/hg"
	"github.com/jubalh/gontributions/vcs/mediawiki"
	"github.com/jubalh/gontributions/vcs/obs"
)

// From contributions.go
var PullSources bool
var logwriter *bufio.Writer

// Project hold all important information
// about a project.
type Project struct {
	Name        string
	Description string
	URL         string
	Gitrepos    []string
	Hgrepos     []string
	MediaWikis  []mediawiki.MediaWiki
	Obs         []obs.OpenBuildService
	Debian      []string
	Tags        []string
	Role        string
}

// Configuration holds the users E-Mail adresses
// and Projects he contributed to.
type Configuration struct {
	Emails   []string
	Projects []Project
}

// Contribution holds the Projects the user
// contributed to and a the ammounts of contributions
type Contribution struct {
	Project Project
	Count   int
}

func logRepoError(w io.Writer, action string, repo string, errMsg string, mode int) {
	if strings.HasPrefix(errMsg, "\n") {
		util.PrintInfoF(w, "%s %s:%s", mode, action, repo, errMsg)
	} else {
		util.PrintInfoF(w, "%s %s: %s", mode, action, repo, errMsg)
	}
}

// scan is a helper function for ScanContributions which takes care of the git part
func scan(v vcs.VCS, repos []string, emails []string) (int, error) {
	var sum int
	for _, repo := range repos {
		util.PrintInfo(os.Stdout, "Working on "+repo, util.PiTask)
		if PullSources {
			err := vcs.GetLatestRepo(repo, v)
			// if err only update error, but repo is there then still count commits
			if err != nil {
				var cerr *util.RepoError
				if errors.As(err, &cerr) {
					if cerr.Update {
						logRepoError(logwriter, "Cannot update repo", repo, cerr.Error(), util.PiMildError)
					} else if cerr.Clone {
						logRepoError(logwriter, "Cannot checkout repo", repo, cerr.Error(), util.PiMildError)
						continue
					}
				} else {
					logRepoError(logwriter, "Problem loading repo", repo, err.Error(), util.PiMildError)
					continue
				}
			}
		}
		for _, email := range emails {
			path := filepath.Join(v.GetWD(), util.LocalRepoName(repo))
			count, err := v.Count(path, email)
			if err != nil {
				return 0, err
			}

			if count != 0 {
				util.PrintInfoF(os.Stdout, "%s: %d commits", util.PiResult, email, count)
				sum += count
			}
		}
	}
	return sum, nil
}

// scanWiki is a helper function for ScanContributions which takes care of the MediaWiki part
func scanWiki(project Project) int {
	var sum int
	for _, wiki := range project.MediaWikis {
		util.PrintInfoF(os.Stdout, "Working on MediaWiki %s as %s", util.PiTask, wiki.BaseUrl, wiki.User)

		wikiCount, err := mediawiki.GetUserEdits(wiki.BaseUrl, wiki.User)
		if err != nil {
			if errors.Is(err, mediawiki.ErrInvalidURL) {
				util.PrintInfoF(logwriter, "MediaWiki %s (%s): %s", util.PiMildError, wiki.BaseUrl, wiki.User, err.Error())
			} else {
				util.PrintInfoF(logwriter, "MediaWiki %s (%s): %s", util.PiError, wiki.BaseUrl, wiki.User, err.Error())
			}
			continue
		}

		if wikiCount == 0 {
			util.PrintInfoF(logwriter, "No edits for user %s at %s", util.PiMildError, wiki.User, wiki.BaseUrl)
		} else {
			util.PrintInfoF(os.Stdout, "%d edits", util.PiResult, wikiCount)
			sum += wikiCount
		}
	}
	return sum
}

// scanOBS is a helper function for ScanContributions which takes care of the OBS part
func scanOBS(project Project, emails []string) (int, error) {
	var sum int
Loop_obs:
	for _, obsEntry := range project.Obs {
		util.PrintInfo(os.Stdout, "Working on "+obsEntry.Repo, util.PiTask)

		if PullSources {
			err := obs.GetLatestRepo(obsEntry)
			if err != nil {
				var cerr *util.RepoError
				if errors.As(err, &cerr) {
					if cerr.Update {
						logRepoError(logwriter, "Cannot update repo", obsEntry.Repo, cerr.Error(), util.PiMildError)
					} else if cerr.Clone {
						logRepoError(logwriter, "Cannot checkout repo", obsEntry.Repo, cerr.Error(), util.PiMildError)
						continue
					}
				} else {
					logRepoError(logwriter, "Problem loading repo", obsEntry.Repo, err.Error(), util.PiMildError)
					continue
				}
			}
		}
		for _, email := range emails {
			obsCount, err := obs.CountCommits(filepath.Join("repos-obs", obsEntry.Repo), email)
			if err != nil {
				if err == obs.ErrNoChangesFileFound {
					util.PrintInfoF(logwriter, "OBS %s: No .changes file found", util.PiMildError, obsEntry.Repo)
					break Loop_obs
				}
				logRepoError(logwriter, "OBS", obsEntry.Repo, err.Error(), util.PiError)
			}

			if obsCount != 0 {
				util.PrintInfoF(os.Stdout, "%s: %d changes", util.PiResult, email, obsCount)
				sum += obsCount
			}
		}
	}
	return sum, nil
}

func checkNeededBinaries() (map[string]bool, error) {
	m := make(map[string]bool)

	dirs := map[string]string{
		"git": "repos-git",
		"hg":  "repos-hg",
		"osc": "repos-obs",
	}

	for binary, dir := range dirs {
		if util.BinaryInstalled(binary) {
			m[binary] = true
			if err := os.MkdirAll(dir, 0755); err != nil {
				return nil, fmt.Errorf("cannot create directory %s: %w", dir, err)
			}
		}
	}

	m["debian"] = true
	if err := os.MkdirAll("repos-debian", 0755); err != nil {
		return nil, fmt.Errorf("cannot create directory repos-debian: %w", err)
	}

	return m, nil
}

func printBinaryInfos(binary map[string]bool) {
	if !binary["git"] {
		util.PrintInfo(logwriter, "git is not installed. git repositories will be skipped", util.PiMildError)
	}
	if !binary["hg"] {
		util.PrintInfo(logwriter, "hg is not installed. Mercurial repositories will be skipped", util.PiMildError)
	}
	if !binary["osc"] {
		util.PrintInfo(logwriter, "osc is not installed. osc repositories will be skipped", util.PiMildError)
	}
}

// ScanContributions takes a Configuration containing a list of emails
// and a list of projects and returns a list of Contributions
// which contain of a project, how often a user contributed to it and
// description of the project.
func ScanContributions(configuration Configuration) ([]Contribution, error) {
	contributions := []Contribution{}

	logfile, err := os.Create("errors.log")
	if err != nil {
		return nil, err
	}
	defer logfile.Close()
	logwriter = bufio.NewWriter(logfile)
	defer logwriter.Flush()

	binary, err := checkNeededBinaries()
	if err != nil {
		return nil, err
	}
	printBinaryInfos(binary)

	for _, project := range configuration.Projects {
		var sumCount int

		if binary["git"] {
			g := git.NewGit()
			sum, err := scan(g, project.Gitrepos, configuration.Emails)
			if err != nil {
				util.PrintInfoF(logwriter, "Error scanning project %s: %s", util.PiError, project.Name, err.Error())
				return nil, err
			}
			sumCount += sum
		}

		if binary["hg"] {
			h := hg.NewHg()
			sum, err := scan(h, project.Hgrepos, configuration.Emails)
			if err != nil {
				util.PrintInfoF(logwriter, "Error scanning project %s: %s", util.PiError, project.Name, err.Error())
				return nil, err
			}
			sumCount += sum
		}

		if binary["debian"] {
			d := debian.NewDebian()
			sum, err := scan(d, project.Debian, configuration.Emails)
			if err != nil {
				util.PrintInfoF(logwriter, "Error scanning project %s: %s", util.PiError, project.Name, err.Error())
				return nil, err
			}
			sumCount += sum
		}

		if binary["osc"] {
			sum, err := scanOBS(project, configuration.Emails)
			if err != nil {
				util.PrintInfoF(logwriter, "Error scanning project %s: %s", util.PiError, project.Name, err.Error())
				return nil, err
			}
			sumCount += sum
		}

		sum := scanWiki(project)
		sumCount += sum

		if sumCount > 0 {
			c := Contribution{project, sumCount}
			contributions = append(contributions, c)
		}
	}

	logwriter.Flush()
	return contributions, nil
}
