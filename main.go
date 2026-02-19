package main

import (
	"bufio"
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

func Access() *console {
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

func main() {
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

		for fragment := range flatten(read()) {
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

	c := Access()
	for {
		select {
		case content := <-newContent:
			c.Update(content)
		case <-newBlock:
			c.New()
		case <-eof:
			return
		}
	}
}

func read() chan string {
	ch := make(chan string)

	go func() {
		var income *os.File
		if len(os.Args) > 1 {
			f, err := os.Open(os.Args[1])
			if err != nil {
				panic(err)
			}
			income = f
			defer f.Close()
		} else {
			income = os.Stdin
		}

		defer close(ch)

		scanner := bufio.NewScanner(income)
		for scanner.Scan() {
			ch <- scanner.Text() + "\n"
		}
	}()

	return ch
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
