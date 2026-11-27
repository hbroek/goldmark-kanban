package kanban

import (
	"strconv"

	"github.com/yuin/goldmark/ast"
)

// Board is a block node holding one or more columns.
type Board struct {
	ast.BaseBlock
}

// KindBoard is the NodeKind of Board.
var KindBoard = ast.NewNodeKind("KanbanBoard")

// Kind implements ast.Node.
func (n *Board) Kind() ast.NodeKind { return KindBoard }

// Dump implements ast.Node.
func (n *Board) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

// Column is a block node whose first child is its *ast.Heading, followed by
// zero or more cards.
type Column struct {
	ast.BaseBlock

	// Complete is true if the column carries the Obsidian "**Complete**" marker.
	Complete bool
}

// KindColumn is the NodeKind of Column.
var KindColumn = ast.NewNodeKind("KanbanColumn")

// Kind implements ast.Node.
func (n *Column) Kind() ast.NodeKind { return KindColumn }

// Dump implements ast.Node.
func (n *Column) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Complete": strconv.FormatBool(n.Complete)}, nil)
}

// Card is a block node holding the content of one task list item, including its
// task checkbox.
type Card struct {
	ast.BaseBlock

	// Done is true if the task is checked.
	Done bool
}

// KindCard is the NodeKind of Card.
var KindCard = ast.NewNodeKind("KanbanCard")

// Kind implements ast.Node.
func (n *Card) Kind() ast.NodeKind { return KindCard }

// Dump implements ast.Node.
func (n *Card) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Done": strconv.FormatBool(n.Done)}, nil)
}
