package gates

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// go run puts the bin directory of the toolchain it runs under first on PATH and sets GOROOT to it,
// and when go.mod made go switch toolchains that is not the Go the user had. Only a PATH that still has
// the user's go behind the injected directory can be recovered, so anything else is left as it is.
func beforeToolchainSwitch(environ []string, exe string) []string {
	dirs := filepath.SplitList(envValue(environ, "PATH"))
	if !startedByGoRun(exe) || len(dirs) < 2 {
		return environ
	}
	goroot := envValue(environ, "GOROOT")
	if goroot != "" && filepath.Join(goroot, "bin") != dirs[0] {
		return environ
	}
	running := findIn(dirs[:1], "go")
	user := findIn(dirs[1:], "go")
	if running == "" || user == "" || isSameFile(running, user) {
		return environ
	}
	env := slices.DeleteFunc(slices.Clone(environ), func(entry string) bool {
		return strings.HasPrefix(entry, "PATH=") || strings.HasPrefix(entry, "GOROOT=")
	})
	return append(env, "PATH="+strings.Join(dirs[1:], string(os.PathListSeparator)))
}

func startedByGoRun(exe string) bool {
	elements := strings.Split(filepath.ToSlash(filepath.Dir(exe)), "/")
	return slices.ContainsFunc(elements, func(element string) bool {
		return strings.HasPrefix(element, "go-build")
	})
}

func envValue(environ []string, key string) string {
	entries := slices.Backward(environ)
	for _, entry := range entries {
		if value, found := strings.CutPrefix(entry, key+"="); found {
			return value
		}
	}
	return ""
}

func findIn(dirs []string, name string) string {
	for _, dir := range dirs {
		if !filepath.IsAbs(dir) {
			continue
		}
		if found, err := exec.LookPath(filepath.Join(dir, name)); err == nil {
			return found
		}
	}
	return ""
}

func isSameFile(a, b string) bool {
	first, err := os.Stat(a)
	if err != nil {
		return false
	}
	second, err := os.Stat(b)
	return err == nil && os.SameFile(first, second)
}
