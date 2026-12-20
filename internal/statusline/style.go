package statusline

import (
	"strconv"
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

// joinSegments joins the segments of a line with " • ", dropping empty ones so
// an absent segment leaves no dangling separator.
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

// fgRGB is the 24-bit truecolor foreground sequence for an RGB triple.
func fgRGB(c [3]int) string {
	return "\x1b[38;2;" + strconv.Itoa(c[0]) + ";" + strconv.Itoa(c[1]) + ";" + strconv.Itoa(c[2]) + "m"
}

// badge is a bracketed badge with no fill: brackets and text all light grey,
// so it reads as quiet detail.
func badge(text string) string { return paint(lightGrey, "["+text+"]") }

// filledBadge is a bracketed badge with a muted fill between light-grey
// brackets. Each badge keeps one fixed fill, so it reads as a label and never
// as a severity signal.
func filledBadge(text, fill string) string {
	return lightGrey + "[" + fill + text + lightGrey + "]" + reset
}

// hyperlink makes text a clickable OSC 8 terminal link to url.
func hyperlink(url, text string) string {
	return "\x1b]8;;" + url + "\a" + text + "\x1b]8;;\a"
}

// fitColumns middle-truncates s to columns/share characters, never fewer than
// floor. columns is 0 when Claude Code did not report a width; s then stays
// whole. Call it on plain text only, before any color codes.
func fitColumns(s string, columns, share, floor int) string {
	if columns <= 0 {
		return s
	}
	return truncateMiddle(s, max(columns/share, floor))
}

// truncateMiddle shortens s to at most limit runes, replacing the middle with
// "…" so both ends stay readable. It counts runes, not display columns, as the
// original bash did.
func truncateMiddle(s string, limit int) string {
	r := []rune(s)
	if len(r) <= limit || limit < 5 {
		return s
	}
	keep := limit - 1
	head := (keep + 1) / 2
	tail := keep - head
	return string(r[:head]) + "…" + string(r[len(r)-tail:])
}

// clockLayout is a time of day, shared by the 5h reset badge and the cache
// badge.
const clockLayout = "3:04 PM"

func localTime(epoch int64, layout string) string {
	return time.Unix(epoch, 0).Format(layout)
}
