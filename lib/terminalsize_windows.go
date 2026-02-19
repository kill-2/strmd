//go:build windows

package lib

import (
	"os"

	"golang.org/x/sys/windows"
)

func (c *console) Size() (cols, rows int) {
	if c.output.Writer() == nil {
		return
	}
	file, ok := c.output.Writer().(*os.File)
	if !ok {
		return
	}
	var infos windows.ConsoleScreenBufferInfo
	if err := windows.GetConsoleScreenBufferInfo(windows.Handle(file.Fd()), &infos); err != nil {
		panic(err)
	}
	return int(infos.Window.Right - infos.Window.Left + 1), int(infos.Window.Bottom - infos.Window.Top + 1)
}
