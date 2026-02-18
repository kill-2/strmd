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

	var (
		mtx sync.Mutex
		md  string
	)
	ch := make(chan struct{})
	go func() {
		scanner := bufio.NewScanner(income)
		content := ""
		for scanner.Scan() {
			content += scanner.Text()
			content += "\n"
			time.Sleep(time.Millisecond * 300)
			out, _ := glamour.Render(content, "dracula")
			mtx.Lock()
			md = out
			mtx.Unlock()
		}
		close(ch)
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
	<-ch
	liveterm.Stop(false)
}
