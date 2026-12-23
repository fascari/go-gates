//go:build !someday

package passthrough

func tagged(text string) string {
	return untagged(text)
}

func untagged(text string) string {
	return text + "!"
}

func callsTagged() string {
	return tagged("a")
}
