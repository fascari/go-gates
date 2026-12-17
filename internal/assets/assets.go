package assets

import _ "embed"

var (
	//go:embed golangci.example.yml
	KitGolangci string

	//go:embed style-greps.sh
	StyleGreps string
)
