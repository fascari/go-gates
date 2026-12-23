package repeatedliteral

import (
	"flag"
	"fmt"
	"time"
)

const (
	noLabel = ""
	noGroup = ""
)

func find(id, label, group string) string {
	return id + label + group
}

func renew(days, fee int, isPaid, isLate bool) {}

func notify(id string, done, failed func()) {}

func join(separator string, parts ...string) string {
	return separator + fmt.Sprint(parts)
}

func repeated(lookup func(a, b string) string) {
	find("LOAN001", "", "")                // want `"" repeated side by side`
	find("", "", "")                       // want `"" repeated side by side`
	find("LOAN001", "", ``)                // want `"" repeated side by side`
	renew(0, 0, true, false)               // want `0 repeated side by side`
	renew(14, 2, true, true)               // want `true repeated side by side`
	renew(14, 2, false, false)             // want `false repeated side by side`
	notify("LOAN001", nil, nil)            // want `nil repeated side by side`
	lookup("", "")                         // want `"" repeated side by side`
	fmt.Println(find("a", "", ("")) + "!") // want `"" repeated side by side`
}

func accepted() {
	var label string
	flags := flag.NewFlagSet("loan", flag.ContinueOnError)
	flags.StringVar(&label, "label", "", "")
	flag.StringVar(&label, "label", "", "")
	find("LOAN001", noLabel, noGroup)
	find("", "LOAN001", "")
	find("LOAN001", "a", "a")
	renew(7, 7, true, false)
	renew(0, 1, false, true)
	join("", "", "")
	join(",", "", "")
	fmt.Println(0, 0, nil, nil)
	time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	_ = make([]int, 0, 0)
	_ = []string{"", ""}
}
