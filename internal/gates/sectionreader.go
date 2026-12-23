package gates

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const (
	listNone listMode = iota
	listChecks
	listWaivers
)

var (
	sectionLabel = regexp.MustCompile(`^[A-Za-z][A-Za-z -]*:`)
)

type (
	listMode int

	sectionReader struct {
		config repoConfig
		mode   listMode
	}
)

func (s *sectionReader) read(line string) {
	switch {
	case strings.HasPrefix(line, labelChecks):
		s.startList(line, listChecks)
	case strings.HasPrefix(line, labelWaivers):
		s.startList(line, listWaivers)
	case strings.HasPrefix(line, labelSources):
		s.mode = listNone
		s.config.ciSources = append(s.config.ciSources, valuesOf(line)...)
	case strings.HasPrefix(line, labelDomains):
		s.mode = listNone
		s.config.domains = valuesOf(line)
		s.config.noDomains = labelValue(line) == noneValue
	case strings.HasPrefix(line, labelDocs):
		s.mode = listNone
		s.config.docComments = cmp.Or(labelValue(line), emptyValue)
	case strings.HasPrefix(line, labelUpdated):
		s.mode = listNone
		s.config.configDate = labelValue(line)
	case strings.HasPrefix(line, bulletPrefix):
		s.readBullet(strings.TrimSpace(strings.TrimPrefix(line, bulletPrefix)))
	default:
		s.mode = listNone
		s.rejectUnknownLabel(line)
	}
}

func (s *sectionReader) startList(line string, mode listMode) {
	s.mode = mode
	switch labelValue(line) {
	case "":
	case noneValue:
		s.mode = listNone
	default:
		s.config.problems = append(s.config.problems,
			fmt.Sprintf("%q is not read; write one bullet per item below the label", strings.TrimSpace(line)))
	}
}

func (s *sectionReader) rejectUnknownLabel(line string) {
	label := sectionLabel.FindString(line)
	if label != "" && !slices.Contains([]string{"Go version:", "Test:", "golangci config:", "Mocks:"}, label) {
		s.config.problems = append(s.config.problems, fmt.Sprintf("unknown label %q", label))
	}
}

func (s *sectionReader) readBullet(value string) {
	if value == "" {
		return
	}
	switch s.mode {
	case listChecks:
		s.readCheck(value)
	case listWaivers:
		code, _, _ := strings.Cut(value, ":")
		if code = strings.TrimSpace(code); code != "" {
			s.config.waive = append(s.config.waive, code)
		}
	default:
	}
}

func (s *sectionReader) readCheck(value string) {
	if name, isCIOnly := strings.CutPrefix(value, ciOnlyPrefix); isCIOnly {
		s.config.ciOnly = append(s.config.ciOnly, ciOnlyName(name))
		return
	}
	s.config.repoLints = append(s.config.repoLints, withoutClosingCIMarker(value))
}

func withoutClosingCIMarker(command string) string {
	before, rest, hasMarker := strings.Cut(command, ciMarker)
	if hasMarker && strings.HasSuffix(strings.TrimSpace(rest), ")") {
		return strings.TrimSpace(before)
	}
	return command
}

func ciOnlyName(text string) string {
	if name, _, hasMarker := strings.Cut(text, ciMarker); hasMarker {
		return name
	}
	name, _, _ := strings.Cut(text, ", ")
	return name
}

func valuesOf(line string) []string {
	value := labelValue(line)
	if value == noneValue {
		return nil
	}
	return strings.Fields(value)
}

func labelValue(line string) string {
	_, value, _ := strings.Cut(line, ":")
	return strings.TrimSpace(value)
}
