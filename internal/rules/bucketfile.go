package rules

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	codeBucketFile = "S25"
)

var (
	useCaseTypes = regexp.MustCompile(`/usecase/[^/]+/types\.go$`)
)

func bucketFile() *analysis.Analyzer {
	return fileAnalyzer("bucketfile", "reports a file named for a bucket, such as types.go or utils.go", fileRule{
		code:      codeBucketFile,
		message:   "file named for a bucket; put each declaration in the file of what it models",
		forbidden: isBucket,
	})
}

func isBucket(path string) bool {
	buckets := []string{"types", "util", "utils", "helper", "helpers", "common", "misc", "shared"}
	name := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(path), ".go"), "_test")
	return slices.Contains(buckets, name) && !useCaseTypes.MatchString(filepath.ToSlash(path))
}
