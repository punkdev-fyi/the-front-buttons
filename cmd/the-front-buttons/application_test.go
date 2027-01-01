package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/TheScottBot/the-front-buttons/internal/platform"
	"github.com/TheScottBot/the-front-buttons/internal/render"
)

// TestWriteApplication_HoldsTheProgramItsIconAndItsDescription: the install
// script signs what this writes, so it must be whole.
func TestWriteApplication_HoldsTheProgramItsIconAndItsDescription(t *testing.T) {
	t.Parallel()

	program := filepath.Join(t.TempDir(), "built")

	programError := os.WriteFile(program, []byte("the program"), 0o600)
	if programError != nil {
		t.Fatal(programError)
	}

	application := filepath.Join(t.TempDir(), "staged", "The Front Buttons.app")

	writeError := writeApplication(application, program)
	if writeError != nil {
		t.Fatal(writeError)
	}

	icon, iconError := render.AppIconFile()
	if iconError != nil {
		t.Fatal(iconError)
	}

	for path, want := range map[string][]byte{
		"Contents/MacOS/the-front-buttons":     []byte("the program"),
		"Contents/Info.plist":                  []byte(platform.ApplicationInfo(buildVersion())),
		"Contents/Resources/FrontButtons.icns": icon,
	} {
		//nolint:gosec // the test's own folder
		got, readError := os.ReadFile(filepath.Join(application, filepath.FromSlash(path)))
		if readError != nil {
			t.Error(readError)
		} else if !bytes.Equal(got, want) {
			t.Errorf("%s: not what was wanted", path)
		}
	}
}

// TestWriteApplication_RefusesAFolderThatExists: it never writes over an
// application in use.
func TestWriteApplication_RefusesAFolderThatExists(t *testing.T) {
	t.Parallel()

	existing := t.TempDir()

	writeError := writeApplication(existing, "unused")
	if writeError == nil {
		t.Fatal("want a folder that exists refused")
	}

	entries, readError := os.ReadDir(existing)
	if readError != nil || len(entries) != 0 {
		t.Fatalf("want it left alone, got %v, %v", entries, readError)
	}
}
