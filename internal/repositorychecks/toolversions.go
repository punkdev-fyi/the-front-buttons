package repositorychecks

import (
	"fmt"
	"io/fs"
	"regexp"
)

// The files that decide which Go is used: mise.toml for anyone using mise, and
// go.mod for continuous integration, whose workflow has to read it from there.
const (
	misePath     = "mise.toml"
	modulePath   = "go.mod"
	workflowPath = ".github/workflows/ci.yml"
)

var (
	miseGo          = regexp.MustCompile(`(?m)^go = "([^"]*)"`)
	moduleGo        = regexp.MustCompile(`(?m)^go (\S+)`)
	moduleToolchain = regexp.MustCompile(`(?m)^toolchain go(\S+)`)
	workflowFromMod = regexp.MustCompile(`(?m)^\s*go-version-file: go\.mod\s*$`)
	workflowOwnGo   = regexp.MustCompile(`(?m)^\s*go-version:`)
)

// CheckToolVersions reports mise.toml naming another Go than continuous
// integration uses. The other tools are left to tools/go.mod, which pins them
// for both.
func CheckToolVersions(repositoryFileSystem fs.FS) ([]Violation, error) {
	contents := map[string][]byte{}

	for _, path := range []string{misePath, modulePath, workflowPath} {
		content, readError := fs.ReadFile(repositoryFileSystem, path)
		if readError != nil {
			return nil, fmt.Errorf("reading %s: %w", path, readError)
		}

		contents[path] = content
	}

	var violations []Violation

	// A toolchain line, where there is one, is what is used in place of the
	// go line.
	wanted := firstGroup(moduleToolchain, contents[modulePath])
	if wanted == "" {
		wanted = firstGroup(moduleGo, contents[modulePath])
	}

	if named := firstGroup(miseGo, contents[misePath]); named == "" || named != wanted {
		violations = append(violations, toolVersionViolation(misePath,
			fmt.Sprintf("must name the Go that go.mod does, %q, found %q", wanted, named)))
	}

	workflow := contents[workflowPath]
	if !workflowFromMod.Match(workflow) || workflowOwnGo.Match(workflow) {
		violations = append(violations, toolVersionViolation(workflowPath,
			"must take its Go version from go.mod, and name none of its own"))
	}

	return violations, nil
}

func toolVersionViolation(path string, detail string) Violation {
	return Violation{Path: path, LineNumber: 1, Rule: RuleToolVersion, Detail: detail}
}

// firstGroup gives what the pattern's group matched first, or nothing.
func firstGroup(pattern *regexp.Regexp, content []byte) string {
	found := pattern.FindSubmatch(content)
	if found == nil {
		return ""
	}

	return string(found[1])
}
