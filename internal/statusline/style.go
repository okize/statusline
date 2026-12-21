package statusline

import (
	"strings"
	"time"
)

// Palette, as raw escape bytes: the original bash emitted these with echo -e,
// and the output stays byte-identical. The 38;5;N entries are fixed xterm-256
// colors; the basic ones (blue, green, yellow, red, white, linkBlue) follow the
// terminal theme.
const (
	blue       = "\x1b[34m"
	green      = "\x1b[32m"
	yellow     = "\x1b[33m"
	orange     = "\x1b[38;5;208m"
	red        = "\x1b[31m"
	lightGrey  = "\x1b[38;5;248m"
	dimGrey    = "\x1b[38;5;242m"
	white      = "\x1b[97m"
	linkBlue   = "\x1b[94m"
	mutedGreen = "\x1b[38;5;108m"
	mutedBlue  = "\x1b[38;5;68m"
	mutedRed   = "\x1b[38;5;167m"
	reset      = "\x1b[0m"
)

// joinSegments drops empty segments, so an absent one leaves no dangling
// separator.
func joinSegments(segments ...string) string {
	var present []string
	for _, s := range segments {
		if s != "" {
			present = append(present, s)
		}
	}
	return strings.Join(present, " • ")
}

func paint(color, s string) string { return color + s + reset }

// badge has no fill, so it reads as quiet detail.
func badge(text string) string { return paint(lightGrey, "["+text+"]") }

// filledBadge keeps one fixed fill per badge, so it reads as a label and never
// as a severity signal.
func filledBadge(text, fill string) string {
	return lightGrey + "[" + fill + text + lightGrey + "]" + reset
}

// hyperlink is an OSC 8 terminal link.
func hyperlink(url, text string) string {
	return "\x1b]8;;" + url + "\a" + text + "\x1b]8;;\a"
}

// fitColumns gives s columns/share runes of a terminal columns wide, never
// fewer than floor, cutting the middle so both ends stay readable. It counts
// runes, not display columns, as the original bash did. columns <= 0 means
// Claude Code reported no width. Pass plain text: color codes would count as
// runes and could be cut in half.
func fitColumns(s string, columns, share, floor int) string {
	limit := max(columns/share, floor)
	r := []rune(s)
	if columns <= 0 || len(r) <= limit {
		return s
	}
	head := limit / 2
	tail := limit - 1 - head
	return string(r[:head]) + "…" + string(r[len(r)-tail:])
}

const clockLayout = "3:04 PM"

// localTime renders Claude Code's epoch-seconds timestamps in the local zone.
func localTime(epoch int64, layout string) string {
	return time.Unix(epoch, 0).Format(layout)
}
