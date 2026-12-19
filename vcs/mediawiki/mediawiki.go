package mediawiki

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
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
