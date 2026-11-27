// Command example converts Markdown on standard input to a standalone HTML
// page with styled kanban boards:
//
//	go run ./_example < _example/board.md > board.html
package main

import (
	"fmt"
	"io"
	"log"
	"os"

	kanban "github.com/hbroek/goldmark-kanban"
	"github.com/yuin/goldmark"
)

func main() {
	source, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	md := goldmark.New(goldmark.WithExtensions(kanban.Extension))
	fmt.Printf("<!doctype html>\n<meta charset=\"utf-8\">\n<meta name=\"color-scheme\" content=\"light dark\">\n"+
		"<style>\nbody { font-family: system-ui, sans-serif; margin: 2rem; }\n%s</style>\n", kanban.CSS)
	if err := md.Convert(source, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
