package main

import (
	"bufio"
	"os"
	"sync"
	"time"

	"github.com/charmbracelet/glamour"
	"github.com/hekmon/liveterm/v2"
)

func main() {
	var (
		mtx sync.Mutex
		md  string
	)
	eof := make(chan struct{})
	go func() {
		whole := ""
		cols, _ := liveterm.GetTermSize()
		renderer, _ := glamour.NewTermRenderer(
			glamour.WithPreservedNewLines(),
			glamour.WithWordWrap(cols/3*2),
			glamour.WithStylePath("dracula"),
		)
		for fragment := range read() {
			whole += fragment
			out, _ := renderer.Render(whole)
			mtx.Lock()
			md = out
			mtx.Unlock()
		}
		close(eof)
	}()

	liveterm.RefreshInterval = 50 * time.Millisecond
	liveterm.Output = os.Stdout
	liveterm.SetMultiLinesUpdateFx(func() []string {
		mtx.Lock()
		rt := md
		mtx.Unlock()
		return []string{rt}
	})

	liveterm.Start()
	<-eof
	liveterm.Stop(false)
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
