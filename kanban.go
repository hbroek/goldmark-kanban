// Package kanban is a goldmark extension that renders specifically shaped task
// lists as kanban boards.
//
// A board is made of level 2 headings (the columns), each followed by a task
// list (the cards):
//
//	<!-- kanban -->
//	## To do
//	- [ ] Write spec
//	## Done
//	- [x] Set up repo
//	<!-- /kanban -->
//
// Boards are opt-in. Either wrap them in the comment markers shown above, or
// start the document with front matter containing "kanban: true" or the
// "kanban-plugin" key written by the Obsidian Kanban plugin.
package kanban

import (
	_ "embed"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

// CSS is a default stylesheet for the rendered boards. The extension never
// writes it into the output; include it in your page if you want it.
//
//go:embed kanban.css
var CSS string

// Extension is a kanban extension with the default settings.
var Extension = New()

// Option configures the extension.
type Option func(*extender)

// WithWholeDocument treats every document as a kanban document, so that no
// front matter or comment markers are needed. Content that is not shaped like a
// column is still rendered as ordinary Markdown.
func WithWholeDocument() Option {
	return func(e *extender) { e.wholeDocument = true }
}

type extender struct {
	wholeDocument bool
}

// New returns a new kanban extension.
func New(opts ...Option) goldmark.Extender {
	e := &extender{}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// Extend implements goldmark.Extender. It also enables extension.TaskList,
// which the cards depend on.
func (e *extender) Extend(m goldmark.Markdown) {
	extension.TaskList.Extend(m)
	m.Parser().AddOptions(
		// Priority 1 runs before the thematic break and setext heading
		// parsers, and after goldmark-meta (0) if that is also in use.
		parser.WithBlockParsers(util.Prioritized(&frontMatterParser{}, 1)),
		parser.WithASTTransformers(util.Prioritized(&transformer{wholeDocument: e.wholeDocument}, 500)),
	)
	m.Renderer().AddOptions(
		renderer.WithNodeRenderers(util.Prioritized(&htmlRenderer{}, 500)),
	)
}
