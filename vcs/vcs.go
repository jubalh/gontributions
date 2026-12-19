package vcs

import (
	"path/filepath"

	"github.com/jubalh/gontributions/util"
)

// Stats holds the number of contributions and the active year range.
type Stats struct {
	Count     int
	FirstYear int
	LastYear  int
}

// Merge combines another Stats into the current one, accumulating the count
// and expanding the year range.
func (s *Stats) Merge(other Stats) {
	s.Count += other.Count

	if other.FirstYear > 0 {
		if s.FirstYear == 0 || other.FirstYear < s.FirstYear {
			s.FirstYear = other.FirstYear
		}
	}
	if other.LastYear > 0 {
		if s.LastYear == 0 || other.LastYear > s.LastYear {
			s.LastYear = other.LastYear
		}
	}
}

// VCS defines an interface for the types Git, OBS etc.
// They all need to clone and update a repo.
// get the working dir and count the commits based on a given email.
type VCS interface {
	CloneRepo(url string, wd string) error
	UpdateRepo(url string, wd string) error
	GetWD() string
	Count(path string, email string) (Stats, error)
}

// GetLatestRepo either clones a new repo or updates an existing one
// into the 'repos' directory.
func GetLatestRepo(url string, v VCS) (err error) {
	local := util.LocalRepoName(url)

	if util.FileExists(filepath.Join(v.GetWD(), local)) {
		err = v.UpdateRepo(url, v.GetWD())
	} else {
		err = v.CloneRepo(url, v.GetWD())
	}
	return
}
