package kanban

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

const (
	openMarker  = "<!-- kanban -->"
	closeMarker = "<!-- /kanban -->"
)

// transformer reshapes headings and task lists into kanban nodes.
type transformer struct {
	wholeDocument bool
}

// Transform implements parser.ASTTransformer.
func (t *transformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	source := reader.Source()
	info := readFrontMatter(source)
	whole := t.wholeDocument || info.kanban

	inRegion := false
	var board *Board // the board that the next column joins, if any
	for node := doc.FirstChild(); node != nil; {
		if marker := markerOf(node, source); marker != "" {
			next := node.NextSibling()
			doc.RemoveChild(doc, node)
			inRegion = marker == openMarker
			board, node = nil, next
			continue
		}
		if !inRegion && !whole {
			board, node = nil, node.NextSibling()
			continue
		}
		if next, ok := skipSettings(doc, node, source); ok {
			node = next // does not end the board
			continue
		}
		col, ok := matchColumn(node, source, info.obsidian)
		if !ok {
			board, node = nil, node.NextSibling()
			continue
		}
		if board == nil {
			board = &Board{}
			doc.InsertBefore(doc, node, board)
		}
		board.AppendChild(board, buildColumn(doc, col))
		node = col.next
	}
}

// markerOf returns the region marker that node consists of, or "".
func markerOf(node ast.Node, source []byte) string {
	block, ok := node.(*ast.HTMLBlock)
	if !ok || block.HTMLBlockType != ast.HTMLBlockType2 {
		return ""
	}
	var b bytes.Buffer
	lines := block.Lines()
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i)
		b.Write(line.Value(source))
	}
	if block.HasClosure() {
		b.Write(block.ClosureLine.Value(source))
	}
	switch s := strings.TrimSpace(b.String()); s {
	case openMarker, closeMarker:
		return s
	}
	return ""
}

type columnMatch struct {
	heading  *ast.Heading
	marker   ast.Node // the "**Complete**" paragraph, or nil
	lists    []*ast.List
	archived []ast.Node // an Obsidian archive section, which is dropped
	next     ast.Node   // the first node after the column
}

// matchColumn reports whether node starts a column: a level 2 heading followed
// only by task lists, up to the next boundary. It does not modify the tree, so
// that anything that does not match is rendered unchanged.
func matchColumn(node ast.Node, source []byte, obsidian bool) (columnMatch, bool) {
	var m columnMatch
	heading, ok := node.(*ast.Heading)
	if !ok || heading.Level != 2 {
		return m, false
	}
	m.heading = heading

	n := heading.NextSibling()
	if isCompleteMarker(n, source) {
		m.marker, n = n, n.NextSibling()
	}
	for ; n != nil; n = n.NextSibling() {
		list, ok := n.(*ast.List)
		if !ok || !isTaskList(list) {
			break
		}
		m.lists = append(m.lists, list)
	}

	// Obsidian puts archived cards after "***" in an "## Archive" section.
	if obsidian && isArchiveStart(n, source) {
		for ; n != nil && !isSettingsStart(n, source) && markerOf(n, source) == ""; n = n.NextSibling() {
			m.archived = append(m.archived, n)
		}
	}
	m.next = n
	return m, isBoundary(n, source)
}

func isBoundary(n ast.Node, source []byte) bool {
	switch v := n.(type) {
	case nil:
		return true
	case *ast.Heading:
		return v.Level <= 2
	case *ast.ThematicBreak:
		return true
	}
	return markerOf(n, source) != "" || isSettingsStart(n, source)
}

func buildColumn(doc *ast.Document, m columnMatch) *Column {
	col := &Column{Complete: m.marker != nil}
	doc.RemoveChild(doc, m.heading)
	col.AppendChild(col, m.heading)
	if m.marker != nil {
		doc.RemoveChild(doc, m.marker)
	}
	for _, list := range m.lists {
		for item := list.FirstChild(); item != nil; item = item.NextSibling() {
			card := &Card{Done: checkbox(item).IsChecked}
			for child := item.FirstChild(); child != nil; {
				next := child.NextSibling()
				card.AppendChild(card, child)
				child = next
			}
			col.AppendChild(col, card)
		}
		doc.RemoveChild(doc, list)
	}
	for _, n := range m.archived {
		doc.RemoveChild(doc, n)
	}
	return col
}

func checkbox(item ast.Node) *east.TaskCheckBox {
	block := item.FirstChild()
	if block == nil {
		return nil
	}
	box, _ := block.FirstChild().(*east.TaskCheckBox)
	return box
}

func isTaskList(list *ast.List) bool {
	for item := list.FirstChild(); item != nil; item = item.NextSibling() {
		if checkbox(item) == nil {
			return false
		}
	}
	return true
}

// paragraphText returns the raw source of a paragraph, trimmed, or "".
func paragraphText(n ast.Node, source []byte) string {
	p, ok := n.(*ast.Paragraph)
	if !ok {
		return ""
	}
	var b bytes.Buffer
	lines := p.Lines()
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i)
		b.Write(line.Value(source))
	}
	return strings.TrimSpace(b.String())
}

func isCompleteMarker(n ast.Node, source []byte) bool {
	return paragraphText(n, source) == "**Complete**"
}

func isArchiveStart(n ast.Node, source []byte) bool {
	if _, ok := n.(*ast.ThematicBreak); !ok {
		return false
	}
	heading, ok := n.NextSibling().(*ast.Heading)
	if !ok || heading.Level != 2 {
		return false
	}
	lines := heading.Lines()
	if lines.Len() != 1 {
		return false
	}
	line := lines.At(0)
	return strings.TrimSpace(string(line.Value(source))) == "Archive"
}

func isSettingsStart(n ast.Node, source []byte) bool {
	return strings.HasPrefix(paragraphText(n, source), "%% kanban:settings")
}

// skipSettings removes the "%% kanban:settings ... %%" block that the Obsidian
// plugin appends to a board, and returns the node following it. An unterminated
// block is left alone.
func skipSettings(doc *ast.Document, node ast.Node, source []byte) (ast.Node, bool) {
	if !isSettingsStart(node, source) {
		return nil, false
	}
	for end := node; end != nil; end = end.NextSibling() {
		s := paragraphText(end, source)
		if !strings.HasSuffix(s, "%%") || (end == node && len(s) <= len("%% kanban:settings")) {
			continue
		}
		next := end.NextSibling()
		for n := node; n != next; {
			following := n.NextSibling()
			doc.RemoveChild(doc, n)
			n = following
		}
		return next, true
	}
	return nil, false
}
