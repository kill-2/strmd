package lib

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/hekmon/liveterm/v2"
	"github.com/muesli/termenv"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/text"
)

type console struct {
	output     *termenv.Output
	linesCount int
	newed      bool
}

func AccessConsole() *console {
	output := termenv.NewOutput(os.Stdout)
	return &console{output: output}
}

func (c *console) Update(str string) {
	c.output.ClearLines(c.linesCount)
	c.linesCount = strings.Count(str, "\n")
	c.output.WriteString(str)
}

func (c *console) New() {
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

	go func() {
		nodeCount := 0
		whole := ""
		block := ""

		cols, _ := liveterm.GetTermSize()
		renderer, _ := glamour.NewTermRenderer(
			glamour.WithPreservedNewLines(),
			glamour.WithWordWrap(cols/3*2),
			glamour.WithStylePath("dracula"),
		)

		parser := goldmark.DefaultParser()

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

	console := AccessConsole()
	for {
		select {
		case content := <-newContent:
			console.Update(content)
		case <-newBlock:
			console.New()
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
