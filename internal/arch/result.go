package arch

import (
	"fmt"
	"io"
	"strings"
)

const (
	levelPass level = iota + 1
	levelWarn
	levelError
)

type (
	level int

	result struct {
		level   level
		message string
		details []string
	}
)

func (l level) label() string {
	switch l {
	case levelWarn:
		return "WARN"
	case levelError:
		return "ERROR"
	default:
		return "PASS"
	}
}

func pass(message string) result {
	return result{
		level:   levelPass,
		message: message,
	}
}

func warn(message string, details ...string) result {
	return result{
		level:   levelWarn,
		message: message,
		details: details,
	}
}

func fail(message string, details ...string) result {
	return result{
		level:   levelError,
		message: message,
		details: details,
	}
}

func (r result) print(out io.Writer) {
	_, _ = fmt.Fprintf(out, "%-5s  %s\n", r.level.label(), r.message)
	for _, detail := range r.details {
		_, _ = fmt.Fprintf(out, "         %s\n", strings.TrimRight(detail, "\n"))
	}
}
