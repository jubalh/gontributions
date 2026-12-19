package util

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestRepoError(t *testing.T) {
	err := &RepoError{
		Clone: true,
		Err:   errors.New("an error")}
	s := err.Error()
	if s != "an error" {
		t.Errorf("Expected 'an error' but got '%s'", s)
	}
}

func TestBinaryInstalled(t *testing.T) {
	if BinaryInstalled("git") == false {
		t.Error("Failed: git should be installed on this computer")
	}
}

func TestFileExists(t *testing.T) {
	if FileExists("testfile") {
		t.Error("Failed: File should not exist")
		return
	}
	err := os.WriteFile("testfile", []byte("foo"), 0644)
	if err != nil {
		t.Errorf("Unexpected error: %s", err)
		return
	}
	if !FileExists("testfile") {
		t.Error("Failed: File should exist")
	}
	os.Remove("testfile")
}

func TestLocalRepoName(t *testing.T) {
	expected := "nudoku"
	actual := LocalRepoName("https://github.com/jubalh/nudoku")
	if actual != expected {
		t.Errorf("Expected '%s' got '%s'", expected, actual)
	}
	expected = "repo.git"
	actual = LocalRepoName("git@somewhere.com:repo.git")
	if actual != expected {
		t.Errorf("Expected '%s' got '%s'", expected, actual)
	}
}

func TestPrintInfo(t *testing.T) {
	var b bytes.Buffer

	msg := "message"

	PrintInfo(&b, msg, PiInfo)
	actual := strings.TrimSpace(b.String())

	if actual != msg {
		t.Errorf("Expected '%s' got '%s'", msg, actual)
	}

	b.Reset()
	PrintInfo(&b, msg, PiMildError)
	if !strings.Contains(b.String(), "Warning:") || !strings.Contains(b.String(), msg) {
		t.Errorf("Expected Warning prefix but got '%s'", b.String())
	}
}

func TestFormatCmdError(t *testing.T) {
	rawErr := errors.New("exit status 1")

	// Empty stderr returns raw error
	if err := FormatCmdError(rawErr, ""); err != rawErr {
		t.Errorf("Expected raw error when stderr is empty, got %v", err)
	}

	// Single line stderr
	singleLine := FormatCmdError(rawErr, "repository not found\n")
	if singleLine.Error() != "repository not found" {
		t.Errorf("Expected 'repository not found', got '%s'", singleLine.Error())
	}

	// Multi line stderr
	multiLine := FormatCmdError(rawErr, "error line 1\nerror line 2\n")
	expected := "\n    error line 1\n    error line 2"
	if multiLine.Error() != expected {
		t.Errorf("Expected '%s', got '%s'", expected, multiLine.Error())
	}
}
