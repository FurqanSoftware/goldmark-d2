package d2

import (
	"io/fs"

	"github.com/d2lang/d2/d2graph"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

type Extender struct {
	Layout  d2graph.LayoutGraph
	ThemeID *int64
	Sketch  bool
	// FS resolves the files that diagrams import. Nil disables imports.
	FS fs.FS `json:"-"`
}

func (e *Extender) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithASTTransformers(
		util.Prioritized(&Transformer{}, 100),
	))
	m.Renderer().AddOptions(renderer.WithNodeRenderers(
		util.Prioritized(&HTMLRenderer{
			Layout:  e.Layout,
			ThemeID: e.ThemeID,
			Sketch:  e.Sketch,
			FS:      e.FS,
		}, 0),
	))
}
