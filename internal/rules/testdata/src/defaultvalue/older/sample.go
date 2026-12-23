//go:build go1.21

package older

func label(text string) string {
	if text == "" {
		text = "loan"
	}
	return text
}
