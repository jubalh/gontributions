package gontrib

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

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

// SafeLogger provides mutex-synchronized logging to an underlying buffered writer.
type SafeLogger struct {
	mu sync.Mutex
	w  *bufio.Writer
}

func (l *SafeLogger) PrintInfo(msg string, mode int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	util.PrintInfo(l.w, msg, mode)
}

func (l *SafeLogger) PrintInfoF(format string, mode int, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	util.PrintInfoF(l.w, format, mode, args...)
}

func (l *SafeLogger) LogRepoError(action string, repo string, errMsg string, mode int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if strings.HasPrefix(errMsg, "\n") {
		util.PrintInfoF(l.w, "%s: %s%s", mode, action, repo, errMsg)
	} else {
		util.PrintInfoF(l.w, "%s: %s - %s", mode, action, repo, errMsg)
	}
}

func (l *SafeLogger) Flush() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Flush()
}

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

// scan is a helper function for ScanContributions which takes care of the git part
func scan(v vcs.VCS, repos []string, emails []string, out io.Writer, logger *SafeLogger) (vcs.Stats, error) {
	var total vcs.Stats
	for _, repo := range repos {
		util.PrintInfo(out, "Working on "+repo, util.PiTask)
		if PullSources {
			err := vcs.GetLatestRepo(repo, v)
			// if err only update error, but repo is there then still count commits
			if err != nil {
				var cerr *util.RepoError
				if errors.As(err, &cerr) {
					if cerr.Update {
						logger.LogRepoError("Cannot update repo", repo, cerr.Error(), util.PiMildError)
					} else if cerr.Clone {
						logger.LogRepoError("Cannot checkout repo", repo, cerr.Error(), util.PiMildError)
						continue
					}
				} else {
					logger.LogRepoError("Problem loading repo", repo, err.Error(), util.PiMildError)
					continue
				}
			}
		}
		path := filepath.Join(v.GetWD(), util.LocalRepoName(repo))
		if !util.FileExists(path) {
			logger.PrintInfoF("Repository does not exist locally: %s", util.PiMildError, repo)
			continue
		}
		for _, email := range emails {
			stats, err := v.Count(path, email)
			if err != nil {
				return vcs.Stats{}, err
			}

			if stats.Count != 0 {
				util.PrintInfoF(out, "%s: %d commits", util.PiResult, email, stats.Count)
				total.Merge(stats)
			}
		}
	}
	return total, nil
}

// scanWiki is a helper function for ScanContributions which takes care of the MediaWiki part
func scanWiki(project Project, out io.Writer, logger *SafeLogger) vcs.Stats {
	var total vcs.Stats
	wd := "repos-mediawiki"
	for _, wiki := range project.MediaWikis {
		util.PrintInfoF(out, "Working on MediaWiki %s as %s", util.PiTask, wiki.BaseUrl, wiki.User)

		if !PullSources {
			if cached, err := mediawiki.LoadBackup(wd, wiki.BaseUrl, wiki.User); err == nil {
				util.PrintInfoF(out, "%d edits (from local backup)", util.PiResult, cached)
				total.Count += cached
			} else {
				logger.PrintInfoF("MediaWiki backup for %s (%s) does not exist locally", util.PiMildError, wiki.BaseUrl, wiki.User)
			}
			continue
		}

		wikiCount, err := mediawiki.GetUserEdits(wiki.BaseUrl, wiki.User)
		if err != nil {
			if cached, backupErr := mediawiki.LoadBackup(wd, wiki.BaseUrl, wiki.User); backupErr == nil && cached > 0 {
				logger.PrintInfoF("MediaWiki %s (%s) unreachable: %s; using local backup (%d edits)", util.PiMildError, wiki.BaseUrl, wiki.User, err.Error(), cached)
				util.PrintInfoF(out, "%d edits (from local backup)", util.PiResult, cached)
				total.Count += cached
				continue
			}

			if errors.Is(err, mediawiki.ErrInvalidURL) {
				logger.PrintInfoF("MediaWiki %s (%s): %s", util.PiMildError, wiki.BaseUrl, wiki.User, err.Error())
			} else {
				logger.PrintInfoF("MediaWiki %s (%s): %s", util.PiError, wiki.BaseUrl, wiki.User, err.Error())
			}
			continue
		}

		if cached, backupErr := mediawiki.LoadBackup(wd, wiki.BaseUrl, wiki.User); backupErr == nil && cached > wikiCount {
			logger.PrintInfoF("MediaWiki %s (%s): local backup has %d edits but server reported %d edits", util.PiMildError, wiki.BaseUrl, wiki.User, cached, wikiCount)
			wikiCount = cached
		} else {
			_ = mediawiki.SaveBackup(wd, wiki.BaseUrl, wiki.User, wikiCount)
		}

		if wikiCount == 0 {
			logger.PrintInfoF("No edits for user %s at %s", util.PiMildError, wiki.User, wiki.BaseUrl)
		} else {
			util.PrintInfoF(out, "%d edits", util.PiResult, wikiCount)
			total.Count += wikiCount
		}
	}
	return total
}

// scanOBS is a helper function for ScanContributions which takes care of the OBS part
func scanOBS(project Project, emails []string, out io.Writer, logger *SafeLogger) (vcs.Stats, error) {
	var total vcs.Stats
Loop_obs:
	for _, obsEntry := range project.Obs {
		util.PrintInfo(out, "Working on "+obsEntry.Repo, util.PiTask)

		if PullSources {
			err := obs.GetLatestRepo(obsEntry)
			if err != nil {
				var cerr *util.RepoError
				if errors.As(err, &cerr) {
					if cerr.Update {
						logger.LogRepoError("Cannot update repo", obsEntry.Repo, cerr.Error(), util.PiMildError)
					} else if cerr.Clone {
						logger.LogRepoError("Cannot checkout repo", obsEntry.Repo, cerr.Error(), util.PiMildError)
						continue
					}
				} else {
					logger.LogRepoError("Problem loading repo", obsEntry.Repo, err.Error(), util.PiMildError)
					continue
				}
			}
		}
		obsPath := filepath.Join("repos-obs", obsEntry.Repo)
		if !util.FileExists(obsPath) {
			logger.PrintInfoF("OBS repository does not exist locally: %s", util.PiMildError, obsEntry.Repo)
			continue
		}
		for _, email := range emails {
			stats, err := obs.CountCommits(obsPath, email)
			if err != nil {
				if err == obs.ErrNoChangesFileFound {
					logger.PrintInfoF("OBS %s: No .changes file found", util.PiMildError, obsEntry.Repo)
					break Loop_obs
				}
				logger.LogRepoError("OBS", obsEntry.Repo, err.Error(), util.PiError)
			}

			if stats.Count != 0 {
				util.PrintInfoF(out, "%s: %d changes", util.PiResult, email, stats.Count)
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

	if err := os.MkdirAll("repos-mediawiki", 0755); err != nil {
		return nil, fmt.Errorf("cannot create directory repos-mediawiki: %w", err)
	}

	return m, nil
}

func printBinaryInfos(binary map[string]bool, logger *SafeLogger) {
	if !binary["git"] {
		logger.PrintInfo("git is not installed. git repositories will be skipped", util.PiMildError)
	}
	if !binary["hg"] {
		logger.PrintInfo("hg is not installed. Mercurial repositories will be skipped", util.PiMildError)
	}
	if !binary["osc"] {
		logger.PrintInfo("osc is not installed. osc repositories will be skipped", util.PiMildError)
	}
}

// ScanContributions takes a Configuration containing a list of emails
// and a list of projects and returns a list of Contributions
// which contain of a project, how often a user contributed to it and
// description of the project.
func ScanContributions(configuration Configuration) ([]Contribution, error) {
	logfile, err := os.Create("errors.log")
	if err != nil {
		return nil, err
	}
	defer logfile.Close()

	safeLog := &SafeLogger{w: bufio.NewWriter(logfile)}
	defer safeLog.Flush()

	binary, err := checkNeededBinaries()
	if err != nil {
		return nil, err
	}
	printBinaryInfos(binary, safeLog)

	numProjects := len(configuration.Projects)
	results := make([]Contribution, numProjects)

	// Bounded worker pool concurrency limit (max 6 workers)
	maxWorkers := 6
	if n := runtime.NumCPU(); n > 0 && n < maxWorkers {
		maxWorkers = n
	}
	sem := make(chan struct{}, maxWorkers)

	var wg sync.WaitGroup
	var stdoutMu sync.Mutex

	for i, project := range configuration.Projects {
		wg.Add(1)
		go func(idx int, p Project) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			var projectBuf bytes.Buffer
			var projectStats vcs.Stats

			if binary["git"] {
				g := git.NewGit()
				stats, err := scan(g, p.Gitrepos, configuration.Emails, &projectBuf, safeLog)
				if err != nil {
					safeLog.PrintInfoF("Error scanning project %s: %s", util.PiError, p.Name, err.Error())
				} else {
					projectStats.Merge(stats)
				}
			}

			if binary["hg"] {
				h := hg.NewHg()
				stats, err := scan(h, p.Hgrepos, configuration.Emails, &projectBuf, safeLog)
				if err != nil {
					safeLog.PrintInfoF("Error scanning project %s: %s", util.PiError, p.Name, err.Error())
				} else {
					projectStats.Merge(stats)
				}
			}

			if binary["debian"] {
				d := debian.NewDebian()
				stats, err := scan(d, p.Debian, configuration.Emails, &projectBuf, safeLog)
				if err != nil {
					safeLog.PrintInfoF("Error scanning project %s: %s", util.PiError, p.Name, err.Error())
				} else {
					projectStats.Merge(stats)
				}
			}

			if binary["osc"] {
				stats, err := scanOBS(p, configuration.Emails, &projectBuf, safeLog)
				if err != nil {
					safeLog.PrintInfoF("Error scanning project %s: %s", util.PiError, p.Name, err.Error())
				} else {
					projectStats.Merge(stats)
				}
			}

			wikiStats := scanWiki(p, &projectBuf, safeLog)
			projectStats.Merge(wikiStats)

			// Print project console output atomically to prevent interleaving
			if projectBuf.Len() > 0 {
				stdoutMu.Lock()
				os.Stdout.Write(projectBuf.Bytes())
				stdoutMu.Unlock()
			}

			if projectStats.Count > 0 {
				results[idx] = Contribution{
					Project:   p,
					Count:     projectStats.Count,
					FirstYear: projectStats.FirstYear,
					LastYear:  projectStats.LastYear,
				}
			}
		}(i, project)
	}

	wg.Wait()

	contributions := make([]Contribution, 0, numProjects)
	for _, c := range results {
		if c.Count > 0 {
			contributions = append(contributions, c)
		}
	}

	return contributions, nil
}
