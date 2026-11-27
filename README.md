# goldmark-kanban

[![Go Reference](https://pkg.go.dev/badge/github.com/hbroek/goldmark-kanban.svg)](https://pkg.go.dev/github.com/hbroek/goldmark-kanban)
[![test](https://github.com/hbroek/goldmark-kanban/actions/workflows/test.yml/badge.svg)](https://github.com/hbroek/goldmark-kanban/actions/workflows/test.yml)

A [goldmark](https://github.com/yuin/goldmark) extension that renders specifically
shaped task lists as kanban boards. The source stays ordinary Markdown, and the
output is static HTML with no JavaScript.

```markdown
<!-- kanban -->
## To do
- [ ] Add drag and drop
- [ ] Support card due dates

## Doing
- [ ] Write the **README**

## Done
- [x] Build the parser
- [x] Set up the repo
<!-- /kanban -->
```

![The rendered board: three columns named To do, Doing and Done](docs/board.png)

## Install

```bash
go get github.com/hbroek/goldmark-kanban
```

## Use

```go
import (
	kanban "github.com/hbroek/goldmark-kanban"
	"github.com/yuin/goldmark"
)

md := goldmark.New(goldmark.WithExtensions(kanban.Extension))
err := md.Convert(source, &buf)
```

The extension enables goldmark's task list extension for you. It also works
alongside `extension.GFM` and `goldmark-meta`.

## Choosing what becomes a board

Boards are opt-in. Use any of these:

| How | Scope |
| --- | --- |
| `<!-- kanban -->` … `<!-- /kanban -->` | The marked region. Without a closing marker, the rest of the document. |
| Front matter with `kanban: true` | The whole document. |
| Front matter with `kanban-plugin: board` | The whole document, in [Obsidian Kanban](https://github.com/mgmeyers/obsidian-kanban) format. |
| `kanban.New(kanban.WithWholeDocument())` | Every document converted by this instance. |

Markers must be on their own lines, outside lists and block quotes. Front matter
that turns on a board is removed from the output.

## What counts as a column

A column is a level 2 heading followed only by task lists (or by nothing, for an
empty column). It ends at the next level 1 or 2 heading, thematic break, kanban
marker or end of document. Adjacent columns form one board.

A section of any other shape, such as one containing a paragraph, a plain list
item or a level 3 heading, is rendered as ordinary Markdown. Nothing is dropped,
but it does split the board in two.

A card may contain anything a list item can, including nested lists.

## Obsidian Kanban files

- A `**Complete**` line under a heading adds the `kanban-column-complete` class.
- The `%% kanban:settings … %%` block is removed.
- The archive (`***` followed by `## Archive`) is not rendered. This applies only
  to documents with the `kanban-plugin` key.
- Plugin syntax inside cards, such as `@{2026-01-31}` dates and `[[links]]`, is
  left as text unless another extension handles it.

## HTML and styling

```html
<div class="kanban">
  <section class="kanban-column">
    <h2>Done</h2>
    <ul class="kanban-cards">
      <li class="kanban-card kanban-card-done"><input checked="" disabled="" type="checkbox"> Set up the repo</li>
    </ul>
  </section>
</div>
```

No styles are written into the output. A default stylesheet is available as the
string `kanban.CSS` ([kanban.css](kanban.css)).

To see a styled page:

```bash
go run ./_example < _example/board.md > board.html
```

## License

[MIT](LICENSE)
