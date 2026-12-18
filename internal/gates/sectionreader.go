package gates

import (
	"strings"
)

const (
	listNone listMode = iota
	listChecks
	listWaivers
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
		s.mode = listChecks
	case strings.HasPrefix(line, labelWaivers):
		s.mode = listWaivers
		if labelValue(line) == noneValue {
			s.mode = listNone
		}
	case strings.HasPrefix(line, labelSources):
		s.mode = listNone
		s.readSources(labelValue(line))
	case strings.HasPrefix(line, labelUpdated):
		s.mode = listNone
		s.config.configDate = labelValue(line)
	case strings.HasPrefix(line, bulletPrefix):
		s.readBullet(strings.TrimSpace(strings.TrimPrefix(line, bulletPrefix)))
	default:
		s.mode = listNone
	}
}

func (s *sectionReader) readSources(value string) {
	if value == noneValue {
		return
	}
	s.config.ciSources = append(s.config.ciSources, strings.Fields(value)...)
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

func labelValue(line string) string {
	_, value, _ := strings.Cut(line, ":")
	return strings.TrimSpace(value)
}
