package repositorychecks_test

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/TheScottBot/the-front-buttons/internal/repositorychecks"
)

// The three files as they should be: mise and go.mod name one version, and
// continuous integration reads go.mod.
const (
	agreedMise     = "[tools]\ngo = \"1.27.5\"\n"
	agreedModule   = "module example\n\ngo 1.27.5\n"
	agreedWorkflow = "      - uses: actions/setup-go@v7\n        with:\n          go-version-file: go.mod\n"
)

func textFile(text string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(text), Mode: 0, ModTime: time.Time{}, Sys: nil}
}

// TestCheckToolVersions_ReportsOnlyFilesThatDisagree plants each way mise and
// continuous integration could come to use different versions of Go.
func TestCheckToolVersions_ReportsOnlyFilesThatDisagree(t *testing.T) {
	t.Parallel()

	for name, planted := range map[string]struct {
		mise, module, workflow string
		want                   int
	}{
		"all agree":               {agreedMise, agreedModule, agreedWorkflow, 0},
		"another Go in mise":      {"[tools]\ngo = \"1.27.4\"\n", agreedModule, agreedWorkflow, 1},
		"a looser Go in mise":     {"[tools]\ngo = \"1.27\"\n", agreedModule, agreedWorkflow, 1},
		"no Go in mise":           {"[tools]\n# go = \"1.27.5\"\n", agreedModule, agreedWorkflow, 1},
		"another Go in go.mod":    {agreedMise, "module example\n\ngo 1.28.0\n", agreedWorkflow, 1},
		"a toolchain in go.mod":   {agreedMise, agreedModule + "\ntoolchain go1.27.6\n", agreedWorkflow, 1},
		"its own Go in CI":        {agreedMise, agreedModule, agreedWorkflow + "          go-version: 1.27.5\n", 1},
		"CI not reading go.mod":   {agreedMise, agreedModule, "      - uses: actions/setup-go@v7\n", 1},
		"CI reading another file": {agreedMise, agreedModule, "          go-version-file: tools/go.mod\n", 1},
	} {
		violations, checkError := repositorychecks.CheckToolVersions(fstest.MapFS{
			"mise.toml":                textFile(planted.mise),
			"go.mod":                   textFile(planted.module),
			".github/workflows/ci.yml": textFile(planted.workflow),
		})
		if checkError != nil {
			t.Fatalf("%s: %v", name, checkError)
		}

		if len(violations) != planted.want {
			t.Errorf("%s: want %d violations, got %v", name, planted.want, violations)
		}
	}
}

func TestCheckToolVersions_ReturnsError_WhenAFileIsMissing(t *testing.T) {
	t.Parallel()

	_, checkError := repositorychecks.CheckToolVersions(fstest.MapFS{"mise.toml": textFile(agreedMise)})
	if checkError == nil {
		t.Fatal("want a missing go.mod reported")
	}
}

// TestRepository_NamesOneGoVersion runs the check over this repository.
func TestRepository_NamesOneGoVersion(t *testing.T) {
	t.Parallel()

	violations, checkError := repositorychecks.CheckToolVersions(os.DirFS(filepath.Join("..", "..")))
	if checkError != nil {
		t.Fatal(checkError)
	}

	for _, violation := range violations {
		t.Error(violation.String())
	}
}
