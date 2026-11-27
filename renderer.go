package kanban

import (
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

type htmlRenderer struct{}

// RegisterFuncs implements renderer.NodeRenderer.
func (r *htmlRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindBoard, r.renderBoard)
	reg.Register(KindColumn, r.renderColumn)
	reg.Register(KindCard, r.renderCard)
	reg.Register(kindFrontMatter, r.renderNothing)
}

func (r *htmlRenderer) renderBoard(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString("<div class=\"kanban\">\n")
	} else {
		_, _ = w.WriteString("</div>\n")
	}
	return ast.WalkContinue, nil
}

func (r *htmlRenderer) renderColumn(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		if node.ChildCount() > 1 {
			_, _ = w.WriteString("</ul>\n")
		}
		_, _ = w.WriteString("</section>\n")
		return ast.WalkContinue, nil
	}
	if node.(*Column).Complete {
		_, _ = w.WriteString("<section class=\"kanban-column kanban-column-complete\">\n")
	} else {
		_, _ = w.WriteString("<section class=\"kanban-column\">\n")
	}
	return ast.WalkContinue, nil
}

func (r *htmlRenderer) renderCard(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		_, _ = w.WriteString("</li>\n")
		return ast.WalkContinue, nil
	}
	// The list is opened by the first card, after the column heading.
	if prev := node.PreviousSibling(); prev == nil || prev.Kind() != KindCard {
		_, _ = w.WriteString("<ul class=\"kanban-cards\">\n")
	}
	if node.(*Card).Done {
		_, _ = w.WriteString("<li class=\"kanban-card kanban-card-done\">")
	} else {
		_, _ = w.WriteString("<li class=\"kanban-card\">")
	}
	if first := node.FirstChild(); first != nil && first.Kind() != ast.KindTextBlock {
		_ = w.WriteByte('\n')
	}
	return ast.WalkContinue, nil
}

func (r *htmlRenderer) renderNothing(util.BufWriter, []byte, ast.Node, bool) (ast.WalkStatus, error) {
	return ast.WalkSkipChildren, nil
}
