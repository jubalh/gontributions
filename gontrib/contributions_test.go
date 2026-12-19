package gontrib

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jubalh/gontributions/vcs/mediawiki"
	"github.com/jubalh/gontributions/vcs/obs"
)

func TestScanContributions(t *testing.T) {
	PullSources = true
	configuration := Configuration{
		Emails: []string{"jubalh@openmailbox.org", "g.bluehut@gmail.com"},
		Projects: []Project{
			{Name: "nudoku", Description: "Ncurses sudoku game", Gitrepos: []string{"https://github.com/jubalh/nudoku"}},
			{Name: "profanity", Description: "Ncurses based XMPP client", URL: "http://profanity.im/", Gitrepos: []string{"https://github.com/boothj5/profanity"}},
			{Name: "Funtoo", Description: "Linux distribution", URL: "http://funtoo.org/", Gitrepos: []string{"https://github.com/funtoo/ego", "https://github.com/funtoo/metro"}, MediaWikis: []mediawiki.MediaWiki{{BaseUrl: "http://funtoo.org", User: "jubalh"}}},
			{Name: "FuntooMediaOnly", Description: "Linux distribution", URL: "http://funtoo.org/", MediaWikis: []mediawiki.MediaWiki{{BaseUrl: "http://funtoo.org", User: "jubalh"}}},
			{Name: "openSUSE", Description: "Linux distribution", URL: "http://opensuse.org/", Obs: []obs.OpenBuildService{{Apiurl: "https://api.opensuse.org", Repo: "utilities/vifm"}}},
		},
	}

	contributions, err := ScanContributions(configuration)
	if err != nil {
		t.Errorf("Got an error scanning contributions: %v", err)
	}
	os.RemoveAll("repos-git")
	os.RemoveAll("repos-obs")
	os.RemoveAll("repos-hg")
	os.RemoveAll("repos-debian")
	os.RemoveAll("repos-mediawiki")

	files, err := filepath.Glob("repos-*")
	if err != nil {
		t.Errorf("Got an error looking for repos- directories: %v", err)
	}
	if len(files) >= 1 {
		s := strings.Join(files, ", ")
		t.Errorf("There are 'repo-' directories still present: %s", s)
	}

	for i, contribution := range contributions {
		if i == 0 && contribution.Count < 80 {
			t.Errorf("Got wrong number of contributions for %s", contribution.Project.Name)
		} else if i == 1 && contribution.Count < 9 {
			t.Errorf("Got wrong number of contributions for %s", contribution.Project.Name)
		} else if i == 2 && contribution.Count < 99 {
			t.Logf("Ignoring potentially wrong number of contributions for %s due to live MediaWiki API flakiness", contribution.Project.Name)
		} else if i == 3 && contribution.Count < 93 {
			t.Logf("Ignoring potentially wrong number of contributions for %s due to live MediaWiki API flakiness", contribution.Project.Name)
		}
	}

}

func TestContributionYears(t *testing.T) {
	c1 := Contribution{Count: 5, FirstYear: 2016, LastYear: 2024}
	if c1.Years() != "2016–2024" {
		t.Errorf("Expected '2016–2024', got '%s'", c1.Years())
	}

	c2 := Contribution{Count: 1, FirstYear: 2021, LastYear: 2021}
	if c2.Years() != "2021" {
		t.Errorf("Expected '2021', got '%s'", c2.Years())
	}

	c3 := Contribution{Count: 10, FirstYear: 0, LastYear: 0}
	if c3.Years() != "" {
		t.Errorf("Expected empty string, got '%s'", c3.Years())
	}
}
