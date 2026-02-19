//go:build unix

package lib

import (
	"os"

	"golang.org/x/sys/unix"
)

func (c *console) Size() (cols, rows int) {
	if c.output.Writer() == nil {
		return
	}
	file, ok := c.output.Writer().(*os.File)
	if !ok {
		return
	}
	ws, err := unix.IoctlGetWinsize(int(file.Fd()), unix.TIOCGWINSZ)
	if err != nil {
		panic(err)
	}
	return int(ws.Col), int(ws.Row)
}
