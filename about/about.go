package about

import (
	_ "embed"

	"github.com/Pratyay360/pratyaysh/libs"
)

//go:embed about.md
var AboutMD string

func RenderMarkdown(width int) (string, error) {
	return libs.RenderMarkdown(AboutMD, width)
}
