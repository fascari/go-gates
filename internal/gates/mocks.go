package gates

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

var (
	mockDependency = regexp.MustCompile(`vektra/mockery|go\.uber\.org/mock|golang/mock`)
	mockGenerate   = regexp.MustCompile(`//go:generate .*(mockery|mockgen)`)
	mockeryConfigs = []string{".mockery.yaml", ".mockery.yml", "mockery.yaml", "mockery.yml"}
)

func generatesMocks(root string) (bool, error) {
	hasConfig := slices.ContainsFunc(mockeryConfigs, func(name string) bool {
		_, err := os.Stat(filepath.Join(root, name))
		return err == nil
	})
	if hasConfig {
		return true, nil
	}
	gomod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return false, fmt.Errorf("reading go.mod: %w", err)
	}
	if mockDependency.Match(gomod) {
		return true, nil
	}
	files, err := walkGoFiles(root)
	if err != nil {
		return false, fmt.Errorf("listing Go files: %w", err)
	}
	for _, name := range files {
		source, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			return false, fmt.Errorf("reading %s: %w", name, err)
		}
		if mockGenerate.Match(source) {
			return true, nil
		}
	}
	return false, nil
}
