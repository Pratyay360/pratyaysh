package projects

import (
	_ "embed"

	"github.com/Pratyay360/pratyaysh/libs"
)

//go:embed project.md
var ProjectMD string

func RenderMarkdown(width int) (string, error) {
	return libs.RenderMarkdown(ProjectMD, width)
}
