package main

import (
	"regexp"
	"strings"
)

var viewportSGR = regexp.MustCompile("\x1b\\[[0-9;]*m")

// Wrap each logical row independently. The renderer emits balanced SGR,
// but a wrapped row can start inside a style. Replay the preceding style
// commands and reset at each physical row so scrolling cannot leak colors
// or lose the continuation's style. This is for internal rendered text.
func wrapScrollableRows(logical []string, width int) []string {
	var out []string
	for _, line := range logical {
		if terminalCellWidth(line) <= width {
			out = append(out,line)
			continue
		}
		active := ""
		for _, row := range strings.Split(wrapStyledBlock(line,width),"\n") {
			prefix := active
			for _, code := range viewportSGR.FindAllString(row,-1) {
				if code == "\x1b[0m" || code == "\x1b[m" {
					active = ""
				} else {
					active += code
				}
			}
			suffix := ""
			if active != "" {
				suffix = "\x1b[0m"
			}
			out = append(out,prefix+row+suffix)
		}
	}
	return out
}
