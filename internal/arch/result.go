package arch

import (
	"fmt"
	"io"
	"strings"
)

type (
	result struct {
		label   string
		message string
		details []string
	}
)

func pass(message string) result {
	return result{
		label:   "PASS",
		message: message,
	}
}

func warn(message string, details ...string) result {
	return result{
		label:   "WARN",
		message: message,
		details: details,
	}
}

func fail(message string, details ...string) result {
	return result{
		label:   "ERROR",
		message: message,
		details: details,
	}
}

func (r result) print(out io.Writer) {
	_, _ = fmt.Fprintf(out, "%-5s  %s\n", r.label, r.message)
	for _, detail := range r.details {
		_, _ = fmt.Fprintf(out, "         %s\n", strings.TrimRight(detail, "\n"))
	}
}
