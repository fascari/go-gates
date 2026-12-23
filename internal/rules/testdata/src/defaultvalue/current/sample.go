package current

import "time"

const defaultDays = 14

type (
	options struct {
		label   string
		days    int
		timeout time.Duration
		next    *options
		limits  limits
		finish  func()
		tags    []string
		value   any
	}

	limits struct {
		label string
	}
)

func finish() {}

func labelOf(string) string {
	return "loan"
}

func reported(opts options, label string, base options) options {
	if label == "" { // want "use cmp.Or"
		label = "loan"
	}
	if "" == opts.label { // want "use cmp.Or"
		opts.label = label
	}
	if opts.days == 0 { // want "use cmp.Or"
		opts.days = defaultDays
	}
	if opts.timeout == 0 { // want "use cmp.Or"
		opts.timeout = 5 * time.Second
	}
	if opts.next == nil { // want "use cmp.Or"
		opts.next = base.next
	}
	if opts.limits.label == "" { // want "use cmp.Or"
		opts.limits.label = base.limits.label
	}
	return opts
}

func evaluated(opts options, labels []string, byID map[string]string, other *options) options {
	if opts.label == "" {
		opts.label = labelOf("a")
	}
	if opts.label == "" {
		opts.label = labels[0]
	}
	if opts.label == "" {
		opts.label = byID["a"]
	}
	if opts.label == "" {
		opts.label = other.label
	}
	if opts.next == nil {
		opts.next = &options{}
	}
	return opts
}

func anotherShape(opts options, label string) options {
	if opts.label == "" {
		opts.label = label
		opts.days = 1
	}
	if opts.label == "" {
		label = "loan"
	}
	if opts.label != "" {
		label = base(opts)
	}
	if opts.label == "none" {
		opts.label = label
	}
	if opts.days <= 0 {
		opts.days = defaultDays
	}
	if opts.label == "" {
		opts.label += label
	}
	if label := opts.label; label == "" {
		label = "loan"
	}
	if opts.days == 0 {
		opts.days = 1
	} else {
		opts.days = 2
	}
	if opts.days > 5 {
		opts.days = 5
	} else if opts.days == 0 {
		opts.days = 1
	}
	return opts
}

func notComparable(opts options, tags []string, text string) options {
	if opts.finish == nil {
		opts.finish = finish
	}
	if opts.tags == nil {
		opts.tags = tags
	}
	if opts.value == nil {
		opts.value = text
	}
	return opts
}

func base(opts options) string {
	return opts.label
}

func overridden(opts options, given *options, label string) options {
	result := options{label: "loan", days: defaultDays, finish: finish}
	if opts.label != "" { // want "use cmp.Or"
		result.label = opts.label
	}
	if 0 != opts.days { // want "use cmp.Or"
		result.days = opts.days
	}
	if given.label != "" { // want "use cmp.Or"
		label = given.label
	}
	result.label = label
	return result
}

func notOverridden(opts options, labels map[string]string, byID map[string]options) options {
	result := options{days: defaultDays, finish: finish}
	if opts.finish != nil {
		result.finish = opts.finish
	}
	if opts.timeout > 0 {
		result.timeout = opts.timeout
	}
	if opts.label != "" {
		labels["a"] = opts.label
	}
	if byID["a"].label != "" {
		result.label = byID["a"].label
	}
	if opts.label != "" {
		result.label = opts.limits.label
	}
	return result
}

func firstError(err, closing error) error {
	if err == nil {
		err = closing
	}
	if closing != nil {
		err = closing
	}
	return err
}
