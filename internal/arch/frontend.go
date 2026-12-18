package arch

const (
	messageW8Ok   = "W8 frontend self-contained under web/"
	messageW8Warn = "W8 package.json at repo root: a browser frontend must be self-contained under web/ " +
		"(web/app source, web/static generated)"
)

func checkFrontendLayout(p *project) ([]result, error) {
	if p.isFile("package.json") {
		return []result{warn(messageW8Warn)}, nil
	}
	if p.isFile("web/package.json") {
		return []result{pass(messageW8Ok)}, nil
	}
	return nil, nil
}
