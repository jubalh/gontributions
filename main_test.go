package main

import (
	"strings"
	"testing"

	"github.com/jubalh/gontributions/gontrib"
)

func TestFillTemplate(t *testing.T) {
	const report = `{{.Summary.ProjectCount}} projects, {{.Summary.TotalContributions}} contributions{{range .Contributions}} / {{.Project.Name}}: {{.Count}}{{end}}`
	contributions := []gontrib.Contribution{
		{Project: gontrib.Project{Name: "One & Two"}, Count: 3},
		{Project: gontrib.Project{Name: "Three"}, Count: 5},
	}
	var out strings.Builder
	fillTemplate(contributions, report, &out)
	if got, want := out.String(), "2 projects, 8 contributions / One &amp; Two: 3 / Three: 5"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	out.Reset()
	fillTemplate(nil, report, &out)
	if got, want := out.String(), "0 projects, 0 contributions"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
