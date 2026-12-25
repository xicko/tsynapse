package licenses

import _ "embed"

//go:embed licenses.txt
var text string

func Text() string {
	return text
}
