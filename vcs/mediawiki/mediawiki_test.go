package mediawiki

import (
	"errors"
	"testing"
)

// This Wiki is almost dead.
// And LXQt has it's own Wiki now so I won't edit this anymore.
// This makes it save as a testing environment since the edits won't change.
const wikiURL = "https://www.funtoo.org"
const invalidURL = "hobbit://mordor.me"
const noURL = "://.."
const wikiUsername = "Jubalh"
const expectedEdits = 93

func TestGetUserEdits(t *testing.T) {
	t.Logf("Querying LXDE wiki for user 'Jubalh'")
	count, err := GetUserEdits(wikiURL, wikiUsername)
	if err != nil {
		// Ignore network, status, or decode json errors because the third-party endpoint is often down or returns 503
		if !errors.Is(err, ErrDecodeJSON) && !errors.Is(err, ErrHTTPGet) && !errors.Is(err, ErrHTTPStatus) {
			t.Errorf("Unexpected Error: %v", err)
		}
		return
	}
	if count != expectedEdits {
		t.Errorf("GetUserEdits returned: %d, expected: %d", count, expectedEdits)
	}
}

func TestGetUserEditsInvalidURL(t *testing.T) {
	t.Logf("Querying invalid URL")
	_, err := GetUserEdits(invalidURL, wikiUsername)

	if err == nil {
		t.Errorf("Should have failed because used invalid URL: %s", invalidURL)
		t.FailNow()
	}

	if !errors.Is(err, ErrHTTPGet) {
		t.Errorf("Should have failed with ErrHTTPGet but got: '%v'", err)
		t.FailNow()
	}
}

func TestGetUserEditsNoHTTPGet(t *testing.T) {
	t.Logf("Parse a non-URL")
	_, err := GetUserEdits(noURL, wikiUsername)

	if err == nil {
		t.Errorf("Should have failed because used URL: %s", invalidURL)
		t.FailNow()
	}

	if !errors.Is(err, ErrInvalidURL) {
		t.Errorf("Should have failed with ErrInvalidURL but got: '%v'", err)
		t.FailNow()
	}
}

func TestMediaWikiBackup(t *testing.T) {
	tempDir := t.TempDir()
	wiki := "https://wiki.example.org"
	user := "tester"
	edits := 42

	// Non-existent backup should return error
	if _, err := LoadBackup(tempDir, wiki, user); err == nil {
		t.Error("Expected error loading non-existent backup")
	}

	// Save backup
	if err := SaveBackup(tempDir, wiki, user, edits); err != nil {
		t.Fatalf("Unexpected error saving backup: %v", err)
	}

	// Load backup
	loaded, err := LoadBackup(tempDir, wiki, user)
	if err != nil {
		t.Fatalf("Unexpected error loading backup: %v", err)
	}
	if loaded != edits {
		t.Errorf("Expected %d edits, got %d", edits, loaded)
	}
}
