package kanban

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

type frontMatterInfo struct {
	kanban   bool // the front matter turns the whole document into a kanban
	obsidian bool // the "kanban-plugin" key is present
}

// readFrontMatter inspects the front matter at the very start of source. It
// does not parse YAML; it only looks for top level "kanban" and
// "kanban-plugin" keys.
func readFrontMatter(source []byte) frontMatterInfo {
	var info frontMatterInfo
	line, rest, _ := bytes.Cut(source, []byte("\n"))
	if !isFence(line) {
		return info
	}
	for len(rest) > 0 {
		line, rest, _ = bytes.Cut(rest, []byte("\n"))
		if isFence(line) {
			return info
		}
		key, value, ok := strings.Cut(string(line), ":")
		if !ok {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		switch key {
		case "kanban":
			info.kanban = info.kanban || strings.EqualFold(value, "true")
		case "kanban-plugin":
			info.kanban, info.obsidian = true, true
		}
	}
	return frontMatterInfo{} // never closed, so not front matter
}

func isFence(line []byte) bool {
	return string(bytes.TrimRight(line, " \t\r\n")) == "---"
}

// frontMatter swallows the front matter of kanban documents so that it is not
// rendered. Other front matter is left alone.
type frontMatter struct {
	ast.BaseBlock
}

var kindFrontMatter = ast.NewNodeKind("KanbanFrontMatter")

func (n *frontMatter) Kind() ast.NodeKind { return kindFrontMatter }

func (n *frontMatter) IsRaw() bool { return true }

func (n *frontMatter) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

type frontMatterParser struct{}

func (p *frontMatterParser) Trigger() []byte { return []byte{'-'} }

func (p *frontMatterParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, segment := reader.PeekLine()
	if segment.Start != 0 || parent.Kind() != ast.KindDocument || !isFence(line) {
		return nil, parser.NoChildren
	}
	if !readFrontMatter(reader.Source()).kanban {
		return nil, parser.NoChildren
	}
	return &frontMatter{}, parser.NoChildren
}

func (p *frontMatterParser) Continue(node ast.Node, reader text.Reader, pc parser.Context) parser.State {
	line, _ := reader.PeekLine()
	reader.AdvanceToEOL()
	if isFence(line) {
		return parser.Close
	}
	return parser.Continue | parser.NoChildren
}

func (p *frontMatterParser) Close(node ast.Node, reader text.Reader, pc parser.Context) {
	node.Parent().RemoveChild(node.Parent(), node)
}

func (p *frontMatterParser) CanInterruptParagraph() bool { return false }

func (p *frontMatterParser) CanAcceptIndentedLine() bool { return false }
