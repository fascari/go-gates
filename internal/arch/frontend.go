package arch

func checkFrontendLayout(p *project) ([]result, error) {
	if p.isFile("package.json") {
		return []result{warn(messageW8Warn)}, nil
	}
	if p.isFile("web/package.json") {
		return []result{pass(messageW8Ok)}, nil
	}
	return nil, nil
}
