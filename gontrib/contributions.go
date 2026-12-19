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
// contributed to and the amounts of contributions and year range.
type Contribution struct {
	Project   Project
	Count     int
	FirstYear int
	LastYear  int
}

// Years returns a formatted string representing the contribution year range.
// Examples: "2016–2024", "2023", or "" if no years are recorded.
func (c Contribution) Years() string {
	if c.FirstYear == 0 && c.LastYear == 0 {
		return ""
	}
	if c.FirstYear == c.LastYear || c.LastYear == 0 {
		return fmt.Sprintf("%d", c.FirstYear)
	}
	if c.FirstYear == 0 {
		return fmt.Sprintf("%d", c.LastYear)
	}
	return fmt.Sprintf("%d–%d", c.FirstYear, c.LastYear)
}

func logRepoError(w io.Writer, action string, repo string, errMsg string, mode int) {
	if strings.HasPrefix(errMsg, "\n") {
		util.PrintInfoF(w, "%s %s:%s", mode, action, repo, errMsg)
	} else {
		util.PrintInfoF(w, "%s %s: %s", mode, action, repo, errMsg)
	}
}

// scan is a helper function for ScanContributions which takes care of the git part
func scan(v vcs.VCS, repos []string, emails []string) (vcs.Stats, error) {
	var total vcs.Stats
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
		path := filepath.Join(v.GetWD(), util.LocalRepoName(repo))
		if !util.FileExists(path) {
			util.PrintInfoF(logwriter, "Repository %s does not exist locally", util.PiMildError, repo)
			continue
		}
		for _, email := range emails {
			stats, err := v.Count(path, email)
			if err != nil {
				return vcs.Stats{}, err
			}

			if stats.Count != 0 {
				util.PrintInfoF(os.Stdout, "%s: %d commits", util.PiResult, email, stats.Count)
				total.Merge(stats)
			}
		}
	}
	return total, nil
}

// scanWiki is a helper function for ScanContributions which takes care of the MediaWiki part
func scanWiki(project Project) vcs.Stats {
	var total vcs.Stats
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
			total.Count += wikiCount
		}
	}
	return total
}

// scanOBS is a helper function for ScanContributions which takes care of the OBS part
func scanOBS(project Project, emails []string) (vcs.Stats, error) {
	var total vcs.Stats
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
		obsPath := filepath.Join("repos-obs", obsEntry.Repo)
		if !util.FileExists(obsPath) {
			util.PrintInfoF(logwriter, "OBS repository %s does not exist locally", util.PiMildError, obsEntry.Repo)
			continue
		}
		for _, email := range emails {
			stats, err := obs.CountCommits(obsPath, email)
			if err != nil {
				if err == obs.ErrNoChangesFileFound {
					util.PrintInfoF(logwriter, "OBS %s: No .changes file found", util.PiMildError, obsEntry.Repo)
					break Loop_obs
				}
				logRepoError(logwriter, "OBS", obsEntry.Repo, err.Error(), util.PiError)
			}

			if stats.Count != 0 {
				util.PrintInfoF(os.Stdout, "%s: %d changes", util.PiResult, email, stats.Count)
				total.Merge(stats)
			}
		}
	}
	return total, nil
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
		var projectStats vcs.Stats

		if binary["git"] {
			g := git.NewGit()
			stats, err := scan(g, project.Gitrepos, configuration.Emails)
			if err != nil {
				util.PrintInfoF(logwriter, "Error scanning project %s: %s", util.PiError, project.Name, err.Error())
				return nil, err
			}
			projectStats.Merge(stats)
		}

		if binary["hg"] {
			h := hg.NewHg()
			stats, err := scan(h, project.Hgrepos, configuration.Emails)
			if err != nil {
				util.PrintInfoF(logwriter, "Error scanning project %s: %s", util.PiError, project.Name, err.Error())
				return nil, err
			}
			projectStats.Merge(stats)
		}

		if binary["debian"] {
			d := debian.NewDebian()
			stats, err := scan(d, project.Debian, configuration.Emails)
			if err != nil {
				util.PrintInfoF(logwriter, "Error scanning project %s: %s", util.PiError, project.Name, err.Error())
				return nil, err
			}
			projectStats.Merge(stats)
		}

		if binary["osc"] {
			stats, err := scanOBS(project, configuration.Emails)
			if err != nil {
				util.PrintInfoF(logwriter, "Error scanning project %s: %s", util.PiError, project.Name, err.Error())
				return nil, err
			}
			projectStats.Merge(stats)
		}

		wikiStats := scanWiki(project)
		projectStats.Merge(wikiStats)

		if projectStats.Count > 0 {
			c := Contribution{
				Project:   project,
				Count:     projectStats.Count,
				FirstYear: projectStats.FirstYear,
				LastYear:  projectStats.LastYear,
			}
			contributions = append(contributions, c)
		}
	}

	logwriter.Flush()
	return contributions, nil
}
