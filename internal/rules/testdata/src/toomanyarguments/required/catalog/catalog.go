package catalog

type Finder interface {
	Find(title, author, year, branch string) string
}
