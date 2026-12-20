package statusline

import (
	"os"
	"regexp"
)

var shortcutStoryRE = regexp.MustCompile(`sc-([0-9]+)`)

// buildTicketLink links a branch named after a Shortcut story (sc-12345) to
// that story. Shortcut URLs need the org slug from STATUSLINE_SHORTCUT_ORG;
// without it there is no link. Pass the full branch name, never the truncated
// one.
func buildTicketLink(branch string) string {
	m := shortcutStoryRE.FindStringSubmatch(branch)
	org := os.Getenv("STATUSLINE_SHORTCUT_ORG")
	if m == nil || org == "" {
		return ""
	}
	return "Shortcut: " + paint(linkBlue, " "+hyperlink("https://app.shortcut.com/"+org+"/story/"+m[1], m[0]))
}
