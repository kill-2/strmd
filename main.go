package main

import (
	"bufio"
	"os"

	"github.com/kill-2/strmd/lib"
)

func main() {
	lib.Print(read())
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
