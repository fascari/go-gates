package gates

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	golangciName = "golangci-lint"
	shimsDir     = "shims"

	searchedPlaces  = "PATH or in the mise shims, the asdf shims, the go install directory, /opt/homebrew/bin or /usr/local/bin"
	installGolangci = "go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest"
)

var (
	unsetShims = []*regexp.Regexp{
		regexp.MustCompile(`(?m)^mise ERROR No version is set for shim: (\S+)`),
		regexp.MustCompile(`(?m)^No version is set for command (\S+)`),
	}
	unknownCommand = regexp.MustCompile(`(?m)^(?:\S+: )*(?:line \d+: )?(\S+): command not found$`)
)

type (
	missingToolError struct {
		name        string
		isUnsetShim bool
	}
)

func (e missingToolError) Error() string {
	text := fmt.Sprintf("%s was not found on %s", e.name, searchedPlaces)
	if e.isUnsetShim {
		text = e.name + " was not found: its mise or asdf shim exists, but no version is set for this directory"
	}
	if e.name == golangciName {
		text += "; install it with: " + installGolangci
	}
	return text
}

func systemToolDirs() []string {
	return []string{"/opt/homebrew/bin", "/usr/local/bin"}
}

// An agent often starts with a short PATH, so the usual homes of tools go after what the user put there.
func withToolDirs(environ, system []string) []string {
	path := envValue(environ, "PATH")
	known := map[string]bool{}
	for _, dir := range filepath.SplitList(path) {
		known[filepath.Clean(dir)] = true
	}
	var added []string
	for _, dir := range slices.Concat(userToolDirs(environ), system) {
		dir = filepath.Clean(dir)
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() || !filepath.IsAbs(dir) || known[dir] {
			continue
		}
		known[dir] = true
		added = append(added, dir)
	}
	if len(added) == 0 {
		return environ
	}
	if path != "" {
		added = slices.Insert(added, 0, path)
	}
	env := slices.DeleteFunc(slices.Clone(environ), func(entry string) bool {
		return strings.HasPrefix(entry, "PATH=")
	})
	return append(env, "PATH="+strings.Join(added, string(os.PathListSeparator)))
}

func userToolDirs(environ []string) []string {
	home := cmp.Or(envValue(environ, "HOME"), envValue(environ, "USERPROFILE"))
	under := func(base string, elements ...string) string {
		if base == "" {
			return ""
		}
		return filepath.Join(slices.Insert(elements, 0, base)...)
	}
	data := cmp.Or(envValue(environ, "XDG_DATA_HOME"), under(home, ".local", "share"))
	mise := cmp.Or(envValue(environ, "MISE_DATA_DIR"), under(data, "mise"))
	asdf := cmp.Or(envValue(environ, "ASDF_DATA_DIR"), under(home, ".asdf"))
	dirs := []string{under(mise, shimsDir), under(asdf, shimsDir)}
	if bin := envValue(environ, "GOBIN"); bin != "" {
		return append(dirs, bin)
	}
	gopath := cmp.Or(envValue(environ, "GOPATH"), under(home, "go"))
	for _, entry := range filepath.SplitList(gopath) {
		dirs = append(dirs, under(entry, "bin"))
	}
	return dirs
}

// findGolangci passes over a shim with no version, because the copy of go install may come after it.
func (c *checker) findGolangci(ctx context.Context) (string, error) {
	missing := missingToolError{
		name: golangciName,
	}
	for _, dir := range filepath.SplitList(envValue(c.env, "PATH")) {
		path := findIn([]string{dir}, golangciName)
		if path == "" {
			continue
		}
		if filepath.Base(dir) != shimsDir {
			return path, nil
		}
		_, err := c.capture(ctx, path, "--version")
		if _, isMissing := errors.AsType[missingToolError](err); !isMissing {
			return path, nil
		}
		missing.isUnsetShim = true
	}
	return "", missing
}

func explainMissing(name, output string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, exec.ErrNotFound) {
		return missingToolError{
			name: name,
		}
	}
	for _, form := range unsetShims {
		if found := form.FindStringSubmatch(output); found != nil {
			return missingToolError{
				name:        found[1],
				isUnsetShim: true,
			}
		}
	}
	if !exitedWith(err, exitCommandNotFound) {
		return err
	}
	if found := unknownCommand.FindStringSubmatch(output); found != nil {
		return missingToolError{
			name: found[1],
		}
	}
	return err
}
