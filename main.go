package main

import (
	"bufio"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/charmbracelet/glamour"
	"github.com/hekmon/liveterm/v2"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/text"
)

func main() {
	var (
		mtx sync.Mutex
		md  string
	)

	newBlock := make(chan struct{})
	oldBlock := make(chan struct{})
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
				<-oldBlock
			}

			out, _ := renderer.Render(block)
			mtx.Lock()
			md = out
			mtx.Unlock()
		}
		close(eof)
	}()

	livetermStart := func() {
		liveterm.RefreshInterval = 50 * time.Millisecond
		liveterm.Output = os.Stdout
		liveterm.SetMultiLinesUpdateFx(func() []string {
			mtx.Lock()
			rt := md
			mtx.Unlock()
			return []string{rt}
		})

		liveterm.Start()
	}

	livetermStop := func() {
		liveterm.ForceUpdate()
		liveterm.Stop(false)
	}

	livetermStart()

	for {
		select {
		case <-newBlock:
			livetermStop()
			livetermStart()
			oldBlock <- struct{}{}
		case <-eof:
			livetermStop()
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
