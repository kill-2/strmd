# strmd

Stream markdown files with real-time rendering in the terminal. Watch your markdown get beautifully formatted and displayed as you type or process it line by line.

## Features

- **Real-time Rendering**: Display markdown content as it arrives, with live updates
- **Syntax Highlighting**: Beautiful terminal output with syntax highlighting using the Dracula color scheme
- **Smart Formatting**: Responsive text wrapping based on terminal width
- **Stream Processing**: Process markdown from files or stdin character-by-character
- **Library API**: Reusable Go library for custom markdown streaming workflows

## Installation

### As a CLI Tool

```bash
go install github.com/kill-2/strmd@latest
```

Or build from source:

```bash
git clone https://github.com/kill-2/strmd
cd strmd
go build -o strmd
```

### As a Library

Add to your Go project:

```bash
go get github.com/kill-2/strmd
```

## Usage

### CLI

#### Read from stdin

```bash
cat file.md | strmd
```

#### Read from a file

```bash
strmd file.md
```

The CLI will render the markdown in your terminal with real-time updates, displaying each new block as it's parsed.

### Library

Import the library in your Go project:

```go
package main

import (
    "github.com/kill-2/strmd/lib"
)
```

#### Basic Usage

The main exported function is `Print`, which accepts a channel of strings and renders them in real-time:

```go
package main

import (
    "chan"
    "github.com/kill-2/strmd/lib"
)

func main() {
    // Create a channel for markdown content
    content := make(chan string)
    
    // Send markdown content
    go func() {
        content <- "# Hello\n"
        content <- "This is a **markdown** document.\n"
        close(content)
    }()
    
    // Print renders the content in the terminal
    lib.Print(content)
}
```

#### Advanced Example - Processing Files

```go
package main

import (
    "bufio"
    "os"
    "github.com/kill-2/strmd/lib"
)

func main() {
    file, err := os.Open("document.md")
    if err != nil {
        panic(err)
    }
    defer file.Close()
    
    content := make(chan string)
    
    go func() {
        scanner := bufio.NewScanner(file)
        for scanner.Scan() {
            content <- scanner.Text() + "\n"
        }
        close(content)
    }()
    
    lib.Print(content)
}
```

#### Custom Content Generation

```go
package main

import (
    "github.com/kill-2/strmd/lib"
)

func main() {
    content := make(chan string)
    
    go func() {
        // Generate markdown dynamically
        content <- "# Generated Content\n"
        content <- "\nThis is created at runtime.\n"
        content <- "- Item 1\n"
        content <- "- Item 2\n"
        close(content)
    }()
    
    lib.Print(content)
}
```

## How It Works

The library processes markdown in three stages:

1. **Parsing**: Markdown is parsed character-by-character as it arrives via the channel
2. **Block Detection**: When a complete block is parsed, it triggers a render update
3. **Terminal Rendering**: Output is rendered using `glamour` with Dracula styling and smart text wrapping

The CLI (`main.go`) simply provides a wrapper around the library that reads input from stdin or a file and pipes it to `lib.Print()`.

## Requirements

- Go 1.24.0 or later
- Terminal that supports ANSI color codes

## Dependencies

- [glamour](https://github.com/charmbracelet/glamour) - Markdown rendering
- [goldmark](https://github.com/yuin/goldmark) - Markdown parsing
- [termenv](https://github.com/muesli/termenv) - Terminal output control

## License

MIT
