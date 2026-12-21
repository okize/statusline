package statusline

import (
	"fmt"
	"testing"
)

func TestModelName(t *testing.T) {
	cases := map[string]struct{ payload, want string }{
		"model alone":         {`{}`, "Test"},
		"effort badge":        {`{"effort": {"level": "xhigh"}}`, "Test [xhigh]"},
		"fast badge":          {`{"fast_mode": true}`, "Test [fast]"},
		"fast follows effort": {`{"effort": {"level": "xhigh"}, "fast_mode": true}`, "Test [xhigh] [fast]"},
		"fast_mode false":     {`{"fast_mode": false}`, "Test"},
	}
	for name, c := range cases {
		assertEqual(t, name, plainLines(t, render(t, c.payload))[0], c.want)
	}

	assertEqual(t, "green name, then muted-green badges between light-grey brackets",
		lines(t, render(t, `{"effort": {"level": "xhigh"}, "fast_mode": true}`))[0],
		"\x1b[32mTest\x1b[0m \x1b[38;5;248m[\x1b[38;5;108mxhigh\x1b[38;5;248m]\x1b[0m \x1b[38;5;248m[\x1b[38;5;108mfast\x1b[38;5;248m]\x1b[0m")
}

func TestRateWindows(t *testing.T) {
	cases := map[string]struct{ payload, want string }{
		"5h with its reset time": {
			`{"rate_limits": {"five_hour": {"used_percentage": 18, "resets_at": 1788000000}}}`,
			"Test • 18% 5h [10:40 AM]"},
		"7d alone, reset dated": {
			`{"rate_limits": {"seven_day": {"used_percentage": 55, "resets_at": 1788000000}}}`,
			"Test • 55% 7d [8/29/26 10:40 AM]"},
		"both windows": {
			`{"rate_limits": {"five_hour": {"used_percentage": 18}, "seven_day": {"used_percentage": 90}}}`,
			"Test • 18% 5h • 90% 7d"},
		"rounds half to even": {
			`{"rate_limits": {"five_hour": {"used_percentage": 84.5}, "seven_day": {"used_percentage": 85.5}}}`,
			"Test • 84% 5h • 86% 7d"},
		"rate data without usage needs no placeholders": {
			`{"rate_limits": {"seven_day": {"used_percentage": 12}}, "context_window": {"current_usage": null}}`,
			"Test • 12% 7d"},
	}
	for name, c := range cases {
		assertEqual(t, name, plainLines(t, render(t, c.payload))[0], c.want)
	}
}

// Usage colors the percentage; the reset badge stays blue whatever the usage.
func TestRateWindowColors(t *testing.T) {
	for pct, color := range map[int]string{69: blue, 70: yellow, 84: yellow, 85: red} {
		window := fmt.Sprintf(`{"rate_limits": {"five_hour": {"used_percentage": %d, "resets_at": %d}}}`, pct, testEpoch)
		assertContains(t, fmt.Sprintf("%d%%", pct), render(t, window),
			fmt.Sprintf("%s%d%% 5h\x1b[0m \x1b[38;5;248m[\x1b[38;5;68m10:40 AM\x1b[38;5;248m]\x1b[0m", color, pct))
	}
}

func TestSessionCost(t *testing.T) {
	cases := map[string]struct{ payload, want string }{
		"rounds to cents":          {`{"cost": {"total_cost_usd": 12.3456}}`, "Test • $12.35"},
		"zero still shows":         {`{"cost": {"total_cost_usd": 0}}`, "Test • $0.00"},
		"follows the rate windows": {`{"rate_limits": {"seven_day": {"used_percentage": 76}}, "cost": {"total_cost_usd": 13.23}}`, "Test • 76% 7d • $13.23"},
		"null":                     {`{"cost": {"total_cost_usd": null}}`, "Test"},
	}
	for name, c := range cases {
		assertEqual(t, name, plainLines(t, render(t, c.payload))[0], c.want)
	}
	assertContains(t, "cost is white", render(t, `{"cost": {"total_cost_usd": 0.42}}`), "\x1b[97m$0.42\x1b[0m")
}
