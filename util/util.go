package util

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Constant to define what a message should be printed like.
// Pi = print information.
const (
	PiInfo = iota
	PiTask
	PiResult
	PiError
	PiMildError
)

// RepoError is a type for errors in repositories.
// Either Update or Clone should be set to true to tell
// where the error occured. Err then contains the error itself.
type RepoError struct {
	Update bool
	Clone  bool
	Err    error
}

func (r RepoError) Error() string {
	return r.Err.Error()
}

// FileExists returns true if the file or directory exists
// otherwise it will return false.
func FileExists(path string) bool {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return false
	}
	return true
}

// BinaryInstalled checks whether binary exists in any path in
// the PATH environment variable.
func BinaryInstalled(binary string) bool {
	_, err := exec.LookPath(binary)
	return err == nil
}

// LocalRepoName returns the last part of an URL behind the slash.
// If the url is 'https://github.com/golang/go' it will return 'go'.
// If the url is 'git@golang.com:go' it will also return 'go'.
func LocalRepoName(url string) string {
	parts := strings.Split(url, "/")
	possibleName := parts[len(parts)-1]
	parts = strings.Split(possibleName, ":")
	return parts[len(parts)-1]
}

// PrintInfo prints text with a marker to easily spot it.
func PrintInfo(w io.Writer, text string, mode int) {
	var pre string

	if w == nil {
		// should not happen
		panic("PrintInfo call without Writer")
	}

	switch {
	case mode == PiInfo:
		pre = ""
	case mode == PiTask:
		pre = "\033[36m*\033[39m "
	case mode == PiResult:
		pre = "\033[35m==>\033[39m "
	case mode == PiError:
		pre = "\033[31mError:\033[39m "
	case mode == PiMildError:
		pre = "\033[33mWarning:\033[39m "
	}

	line := pre + text

	fmt.Fprintf(w, "%s\n", line)
}

// PrintInfoF prints formatable text with a marker to easily spot it.
func PrintInfoF(w io.Writer, text string, mode int, args ...interface{}) {
	PrintInfo(w, fmt.Sprintf(text, args...), mode)
}

// FormatCmdError formats a command execution error using captured stderr.
// If stderr is empty, it returns the original error. If stderr contains output,
// boilerplate exit status is replaced and multi-line output is indented.
func FormatCmdError(err error, stderr string) error {
	errMsg := strings.TrimSpace(stderr)
	if errMsg == "" {
		return err
	}
	lines := strings.Split(errMsg, "\n")
	if len(lines) == 1 {
		return errors.New(errMsg)
	}
	var indented []string
	for _, l := range lines {
		trimmed := strings.TrimSpace(l)
		if trimmed != "" {
			indented = append(indented, "    "+trimmed)
		}
	}
	return fmt.Errorf("\n%s", strings.Join(indented, "\n"))
}
