package lib

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/muesli/termenv"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/text"
)

type console struct {
	output     *termenv.Output
	linesCount int
	newed      bool
}

func accessConsole() *console {
	output := termenv.NewOutput(os.Stdout)
	return &console{output: output}
}

func (c *console) update(str string) {
	c.output.ClearLines(c.linesCount)
	c.linesCount = strings.Count(str, "\n")
	c.output.WriteString(str)
}

func (c *console) moveOn() {
	c.output = termenv.NewOutput(os.Stdout)
	c.linesCount = 0
	if c.newed {
		c.output.CursorUp(1)

	}
	c.newed = true
}

func Print(income chan string) {
	newBlock := make(chan struct{})
	newContent := make(chan string)
	eof := make(chan struct{})

	console := accessConsole()

	cols, _ := console.Size()
	renderer, _ := glamour.NewTermRenderer(
		glamour.WithPreservedNewLines(),
		glamour.WithWordWrap(cols/3*2),
		glamour.WithStylePath("dracula"),
	)

	parser := goldmark.DefaultParser()

	go func() {
		nodeCount := 0
		whole := ""
		block := ""

		for fragment := range flatten(income) {
			whole += fragment
			block += fragment
			textReader := text.NewReader([]byte(whole))
			node := parser.Parse(textReader)
			currNodeCount := node.ChildCount()
			if currNodeCount > nodeCount {
				nodeCount = currNodeCount
				block = fragment
				newBlock <- struct{}{}
			}

			out, _ := renderer.Render(block)
			newContent <- out
		}
		close(eof)
	}()

	for {
		select {
		case content := <-newContent:
			console.update(content)
		case <-newBlock:
			console.moveOn()
		case <-eof:
			return
		}
	}
}

func flatten(strs chan string) chan string {
	chars := make(chan string)

	go func() {
		defer close(chars)

		for str := range strs {
			for _, char := range str {
				chars <- fmt.Sprintf("%c", char)
			}
		}
	}()

	return chars
}
