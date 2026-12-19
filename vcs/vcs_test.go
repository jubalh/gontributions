package vcs

import "testing"

func TestStatsMerge(t *testing.T) {
	var s1 Stats
	s1.Merge(Stats{Count: 5, FirstYear: 2018, LastYear: 2020})

	if s1.Count != 5 || s1.FirstYear != 2018 || s1.LastYear != 2020 {
		t.Errorf("Unexpected stats after first merge: %+v", s1)
	}

	// Merge earlier first year and later last year
	s1.Merge(Stats{Count: 10, FirstYear: 2015, LastYear: 2024})
	if s1.Count != 15 || s1.FirstYear != 2015 || s1.LastYear != 2024 {
		t.Errorf("Unexpected stats after second merge: %+v", s1)
	}

	// Merge zero years should preserve existing years
	s1.Merge(Stats{Count: 3, FirstYear: 0, LastYear: 0})
	if s1.Count != 18 || s1.FirstYear != 2015 || s1.LastYear != 2024 {
		t.Errorf("Unexpected stats after zero-year merge: %+v", s1)
	}
}
