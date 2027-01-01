package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/TheScottBot/the-front-buttons/internal/platform"
	"github.com/TheScottBot/the-front-buttons/internal/render"
)

// An application's folders are for anyone to read, and its program for anyone
// to run, as macOS expects; it holds nothing private.
const (
	applicationFolderMode  = 0o755
	applicationFileMode    = 0o644
	applicationProgramMode = 0o755
)

// printApplication writes the application for this binary, for the install
// script to sign and put in place.
func printApplication(application string) int {
	program, programError := executablePath()
	if programError != nil {
		printError(programError.Error())

		return 1
	}

	writeError := writeApplication(application, program)
	if writeError != nil {
		printError(writeError.Error())

		return 1
	}

	return 0
}

// writeApplication writes the macOS application to a folder that does not
// exist yet, holding a copy of the program, its icon and what macOS reads
// about it.
func writeApplication(application string, program string) error {
	parentError := os.MkdirAll(filepath.Dir(application), applicationFolderMode)
	// Mkdir refuses a folder that exists, so an application in use is never
	// written over.
	folderError := os.Mkdir(application, applicationFolderMode)

	joined := errors.Join(parentError, folderError)
	if joined != nil {
		return fmt.Errorf("making the application: %w", joined)
	}

	icon, iconError := render.AppIconFile()
	if iconError != nil {
		return fmt.Errorf("making the application: %w", iconError)
	}

	contents := filepath.Join(application, "Contents")

	return errors.Join(
		writeApplicationFile(filepath.Join(contents, "Info.plist"), []byte(platform.ApplicationInfo(buildVersion()))),
		writeApplicationFile(filepath.Join(contents, "Resources", platform.ApplicationIconName+".icns"), icon),
		copyProgram(filepath.Join(contents, "MacOS", platform.ProductIdentifier), program),
	)
}

func writeApplicationFile(path string, content []byte) error {
	folderError := os.MkdirAll(filepath.Dir(path), applicationFolderMode)
	if folderError != nil {
		return fmt.Errorf("making the application: %w", folderError)
	}

	writeError := os.WriteFile(path, content, applicationFileMode)
	if writeError != nil {
		return fmt.Errorf("making the application: %w", writeError)
	}

	return nil
}

// copyProgram copies the program to path, ready to run.
func copyProgram(path string, program string) error {
	source, openError := os.Open(program) //nolint:gosec // this binary's own path
	if openError != nil {
		return fmt.Errorf("reading the program: %w", openError)
	}

	defer func() { _ = source.Close() }()

	folderError := os.MkdirAll(filepath.Dir(path), applicationFolderMode)
	if folderError != nil {
		return fmt.Errorf("making the application: %w", folderError)
	}

	//nolint:gosec // a program is for running, see above
	copied, createError := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, applicationProgramMode)
	if createError != nil {
		return fmt.Errorf("copying the program: %w", createError)
	}

	_, copyError := io.Copy(copied, source)

	joined := errors.Join(copyError, copied.Close())
	if joined != nil {
		return fmt.Errorf("copying the program: %w", joined)
	}

	return nil
}
