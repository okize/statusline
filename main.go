package main

import (
	"fmt"
	"io"
	"os"
	"strconv"

	"statusline/internal/statusline"
)

func main() {
	// Claude Code exports the terminal width as COLUMNS. Unset or unparsable
	// reads as 0: unknown, so nothing is truncated.
	columns, _ := strconv.Atoi(os.Getenv("COLUMNS"))

	if len(os.Args) > 1 && os.Args[1] == "git" {
		cwd := ""
		if len(os.Args) > 2 {
			cwd = os.Args[2]
		}
		_, _ = fmt.Print(statusline.RenderGit(cwd, columns))
		return
	}

	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return
	}
	out, err := statusline.Render(data, columns)
	if err != nil {
		return
	}
	_, _ = fmt.Print(out)
}
