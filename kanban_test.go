package kanban_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	kanban "github.com/hbroek/goldmark-kanban"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

func convert(t *testing.T, md goldmark.Markdown, source string) string {
	t.Helper()
	var b bytes.Buffer
	if err := md.Convert([]byte(source), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func newMarkdown() goldmark.Markdown {
	return goldmark.New(goldmark.WithExtensions(kanban.Extension))
}

const board = `## To do

- [ ] Write **spec**

## Done

- [x] Set up repo
`

const boardHTML = `<div class="kanban">
<section class="kanban-column">
<h2>To do</h2>
<ul class="kanban-cards">
<li class="kanban-card"><input disabled="" type="checkbox"> Write <strong>spec</strong></li>
</ul>
</section>
<section class="kanban-column">
<h2>Done</h2>
<ul class="kanban-cards">
<li class="kanban-card kanban-card-done"><input checked="" disabled="" type="checkbox"> Set up repo</li>
</ul>
</section>
</div>
`

func TestRender(t *testing.T) {
	cases := []struct{ name, source, want string }{
		{"markers", "<!-- kanban -->\n" + board + "<!-- /kanban -->\n", boardHTML},
		{"markers without blank lines", "<!-- kanban -->\n## To do\n- [ ] Write **spec**\n## Done\n- [x] Set up repo\n<!-- /kanban -->\n", boardHTML},
		{"unclosed marker", "<!-- kanban -->\n" + board, boardHTML},
		{"front matter", "---\nkanban: true\n---\n\n" + board, boardHTML},
		{"front matter with CRLF", "---\r\nkanban: true\r\n---\r\n\r\n" + strings.ReplaceAll(board, "\n", "\r\n"), boardHTML},
		{"front matter only, no final newline", "---\nkanban: true\n---", ""},
		{"empty column", "<!-- kanban -->\n## Doing\n", "<div class=\"kanban\">\n<section class=\"kanban-column\">\n<h2>Doing</h2>\n</section>\n</div>\n"},
		{"content after region is untouched", "<!-- kanban -->\n## A\n<!-- /kanban -->\n## B\n\n- [ ] c\n",
			"<div class=\"kanban\">\n<section class=\"kanban-column\">\n<h2>A</h2>\n</section>\n</div>\n<h2>B</h2>\n<ul>\n<li><input disabled=\"\" type=\"checkbox\"> c</li>\n</ul>\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := convert(t, newMarkdown(), c.source); got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// Documents that do not ask for a board must render as they would without the
// extension.
func TestNoOptIn(t *testing.T) {
	plain := goldmark.New(goldmark.WithExtensions(extension.TaskList))
	for _, source := range []string{
		board,
		"---\ntitle: x\n---\n\n" + board,
		"---\nkanban: false\n---\n\n" + board,
		"---\nkanban: true\n\n" + board, // front matter never closed
		"text\n\n---\nkanban: true\n---\n",
	} {
		if got, want := convert(t, newMarkdown(), source), convert(t, plain, source); got != want {
			t.Errorf("source %q\ngot:\n%s\nwant:\n%s", source, got, want)
		}
	}
}

// Sections that are not shaped like a column must not be converted.
func TestNonColumns(t *testing.T) {
	plain := goldmark.New(goldmark.WithExtensions(extension.TaskList))
	md := goldmark.New(goldmark.WithExtensions(kanban.New(kanban.WithWholeDocument())))
	for _, source := range []string{
		"## A\n\nsome text\n",
		"## A\n\n- plain item\n",
		"## A\n\n- [ ] task\n- plain item\n",
		"## A\n\n- [ ] task\n\nsome text\n",
		"## A\n\n### Sub\n",
		"# A\n\n- [ ] task\n",
		"%% kanban:settings\n\nnever closed\n",
	} {
		if got, want := convert(t, md, source), convert(t, plain, source); got != want {
			t.Errorf("source %q\ngot:\n%s\nwant:\n%s", source, got, want)
		}
	}
}

func TestWholeDocument(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(kanban.New(kanban.WithWholeDocument())))
	got := convert(t, md, "# Project\n\nIntro.\n\n"+board)
	if want := "<h1>Project</h1>\n<p>Intro.</p>\n" + boardHTML; got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestObsidianFile(t *testing.T) {
	source := "---\n\nkanban-plugin: board\n\n---\n\n" +
		"## To do\n\n- [ ] one\n\n\n" +
		"## Done\n\n**Complete**\n- [x] two\n\n\n" +
		"***\n\n## Archive\n\n- [x] old\n\n" +
		"%% kanban:settings\n```\n{\"kanban-plugin\":\"board\"}\n```\n%%\n"
	want := `<div class="kanban">
<section class="kanban-column">
<h2>To do</h2>
<ul class="kanban-cards">
<li class="kanban-card"><input disabled="" type="checkbox"> one</li>
</ul>
</section>
<section class="kanban-column kanban-column-complete">
<h2>Done</h2>
<ul class="kanban-cards">
<li class="kanban-card kanban-card-done"><input checked="" disabled="" type="checkbox"> two</li>
</ul>
</section>
</div>
`
	if got := convert(t, newMarkdown(), source); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestCardContent(t *testing.T) {
	got := convert(t, newMarkdown(), "<!-- kanban -->\n## A\n\n- [ ] one\n\n  more\n\n  - nested\n\n- [X] two\n")
	for _, want := range []string{
		"<li class=\"kanban-card\">\n<p><input disabled=\"\" type=\"checkbox\"> one</p>\n<p>more</p>\n<ul>\n<li>nested</li>\n</ul>\n</li>",
		"<li class=\"kanban-card kanban-card-done\">\n<p><input checked=\"\"",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

// The extension must coexist with GFM (which also registers task lists), heading
// IDs and XHTML output.
func TestWithOtherOptions(t *testing.T) {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM, kanban.Extension),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(html.WithXHTML()),
	)
	got := convert(t, md, "<!-- kanban -->\n## To do\n- [ ] ~~old~~\n")
	for _, want := range []string{`<h2 id="to-do">`, `<input disabled="" type="checkbox" /> <del>old</del>`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func FuzzConvert(f *testing.F) {
	f.Add("<!-- kanban -->\n" + board)
	f.Add("---\nkanban-plugin: board\n---\n" + board + "***\n## Archive\n%% kanban:settings\n%%\n")
	f.Add("---\nkanban: true\n---")
	md := newMarkdown()
	f.Fuzz(func(t *testing.T, source string) {
		convert(t, md, source)
	})
}

func Example() {
	md := goldmark.New(goldmark.WithExtensions(kanban.Extension))
	source := "<!-- kanban -->\n## To do\n- [ ] Write spec\n<!-- /kanban -->\n"
	var b bytes.Buffer
	if err := md.Convert([]byte(source), &b); err != nil {
		panic(err)
	}
	fmt.Print(b.String())
	// Output:
	// <div class="kanban">
	// <section class="kanban-column">
	// <h2>To do</h2>
	// <ul class="kanban-cards">
	// <li class="kanban-card"><input disabled="" type="checkbox"> Write spec</li>
	// </ul>
	// </section>
	// </div>
}
