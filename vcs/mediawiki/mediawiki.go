package mediawiki

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	// ErrInvalidURL occurs when the URL string cannot be parsed
	ErrInvalidURL = errors.New("not a valid URL")
	// ErrHTTPGet occurs when the HTTP GET request fails
	ErrHTTPGet = errors.New("not able to HTTP GET")
	// ErrHTTPStatus occurs when the server returns a non-200 HTTP status code
	ErrHTTPStatus = errors.New("unexpected HTTP status")
	// ErrDecodeJSON occurs when the JSON response cannot be decoded
	ErrDecodeJSON = errors.New("not able to decode JSON")
	// ErrNoUserReturned occurs when the query result does not contain any user data
	ErrNoUserReturned = errors.New("did not get a 'user' returned")
)

// MediaWiki holds the base URL of the wiki page to which later the
// API call will get appended and the username to the wiki.
type MediaWiki struct {
	BaseUrl string
	User    string
}

// User field in MediaWikis response
type User struct {
	ID    int `json:"userid"`
	Name  string
	Edits int `json:"editcount"`
}

// Query field in MediaWikis response
type Query struct {
	Users []User `json:"users"`
}

// GetUserEdits calls wikiURL MediaWiki API to retrieve the number of edits
// the user username has done.
func GetUserEdits(wikiurl string, username string) (count int, err error) {
	wikiURL, err := url.Parse(wikiurl)
	if err != nil {
		return 0, ErrInvalidURL
	}
	wikiURL.Path += "/api.php"
	parameters := url.Values{}
	parameters.Add("action", "query")
	parameters.Add("list", "users")
	parameters.Add("format", "json")
	parameters.Add("usprop", "editcount")
	parameters.Add("ususers", username)
	wikiURL.RawQuery = parameters.Encode()

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(wikiURL.String())
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrHTTPGet, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("%w: %s", ErrHTTPStatus, resp.Status)
	}

	// MediaWikis response as anon struct
	var response struct {
		Query Query
	}

	decoder := json.NewDecoder(resp.Body)
	err = decoder.Decode(&response)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrDecodeJSON, err)
	}

	if len(response.Query.Users) > 0 {
		count = response.Query.Users[0].Edits
	} else {
		err = ErrNoUserReturned
	}

	return count, err
}

// BackupRecord stores the cached MediaWiki contribution count.
type BackupRecord struct {
	URL         string    `json:"url"`
	User        string    `json:"user"`
	Edits       int       `json:"edits"`
	LastUpdated time.Time `json:"last_updated"`
}

// BackupFilename returns the sanitized filename for a given wiki URL and username.
func BackupFilename(wd string, wikiurl string, username string) string {
	u, err := url.Parse(wikiurl)
	host := wikiurl
	if err == nil && u.Host != "" {
		host = u.Host
	}
	replacer := strings.NewReplacer(
		"://", "_",
		"/", "_",
		":", "_",
		"?", "_",
		"&", "_",
	)
	safeHost := replacer.Replace(host)
	safeUser := replacer.Replace(username)
	return filepath.Join(wd, fmt.Sprintf("%s_%s.json", safeHost, safeUser))
}

// SaveBackup persists the MediaWiki edit count to a JSON record in wd.
func SaveBackup(wd string, wikiurl string, username string, edits int) error {
	record := BackupRecord{
		URL:         wikiurl,
		User:        username,
		Edits:       edits,
		LastUpdated: time.Now().UTC(),
	}
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return err
	}
	filename := BackupFilename(wd, wikiurl, username)
	return os.WriteFile(filename, data, 0644)
}

// LoadBackup reads the cached edit count from the backup file in wd.
func LoadBackup(wd string, wikiurl string, username string) (int, error) {
	filename := BackupFilename(wd, wikiurl, username)
	data, err := os.ReadFile(filename)
	if err != nil {
		return 0, err
	}
	var record BackupRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return 0, err
	}
	return record.Edits, nil
}
