package statusline

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

var truecolorRE = regexp.MustCompile("\x1b\\[38;2;[0-9;]*m")

// The fill is the percentage's share of the bar's squares, and it always
// reveals the gradient from its start.
func TestContextBarFill(t *testing.T) {
	usageLine := func(pct string) string {
		return lines(t, render(t, `{"context_window": {"used_percentage": `+pct+`}}`))[1]
	}
	gradient := truecolorRE.FindAllString(usageLine("100"), -1)
	if len(gradient) != 20 {
		t.Fatalf("a full bar should fill 20 squares, got %d", len(gradient))
	}
	for pct, filled := range map[string]int{"4": 0, "5": 1, "10": 2, "99": 19, "150": 20} {
		line := usageLine(pct)
		got := truecolorRE.FindAllString(line, -1)
		if !slices.Equal(got, gradient[:filled]) {
			t.Errorf("%s%%: want the first %d gradient colors, got %q", pct, filled, got)
		}
		assertEqual(t, pct+"% keeps 20 squares and labels the real percentage",
			strings.SplitN(stripANSI(line), " • ", 2)[0], bar+" ["+pct+"%]")
	}

	assertContains(t, "the skeleton bar is dim", render(t, noUsage),
		"\x1b[38;5;242m"+bar+"\x1b[0m \x1b[38;5;248m[--%]\x1b[0m")
}

// When used_percentage is null the percentage comes from the input tokens.
func TestContextPercentFallback(t *testing.T) {
	cases := map[string]struct{ size, want string }{
		"out of the reported window": {`1000000`, "[6%]"},
		"200k when the size is null": {`null`, "[30%]"},
		"200k when the size is zero": {`0`, "[30%]"},
	}
	for name, c := range cases {
		// 20000 + 5000 + 35000 input tokens; output is not in the context.
		usage := `{"context_window": {"context_window_size": ` + c.size + `, "used_percentage": null,
		  "current_usage": {"input_tokens": 20000, "cache_creation_input_tokens": 5000,
		                    "cache_read_input_tokens": 35000, "output_tokens": 9999}}}`
		assertContains(t, name, plainLines(t, render(t, usage))[1], bar+" "+c.want+" •")
	}
	assertContains(t, "a reported percentage wins", plainLines(t, render(t, `{"context_window": {"used_percentage": 77}}`))[1], "[77%]")
}

func TestCacheBadge(t *testing.T) {
	cases := map[string]struct{ payload, want string }{
		"warm: the time it goes cold": {`{"prompt_cache": {"warm": true, "caching_observed": true, "expires_at": 1788000000}}`, bar + " [50%] [cache 10:40 AM] •"},
		"warm with no expiry":         {`{"prompt_cache": {"warm": true, "caching_observed": true, "expires_at": null}}`, bar + " [50%] [cache warm] •"},
		"cold":                        {`{"prompt_cache": {"warm": false, "caching_observed": true}}`, bar + " [50%] [cache cold] •"},
		"warm absent reads cold":      {`{"prompt_cache": {"caching_observed": true}}`, bar + " [50%] [cache cold] •"},
		"caching not observed":        {`{"prompt_cache": {"warm": true, "caching_observed": false}}`, bar + " [50%] •"},
		"caching_observed absent":     {`{"prompt_cache": {"warm": true, "expires_at": 1788000000}}`, bar + " [50%] •"},
		"prompt_cache null":           {`{"prompt_cache": null}`, bar + " [50%] •"},
		"after /compact":              {`{"context_window": {"current_usage": null}, "prompt_cache": {"caching_observed": true}}`, bar + " [--%] [cache cold] •"},
	}
	for name, c := range cases {
		assertContains(t, name, plainLines(t, render(t, c.payload))[1], c.want)
	}
	assertContains(t, "the badge is light grey", render(t, `{"prompt_cache": {"caching_observed": true}}`), "\x1b[38;5;248m[cache cold]\x1b[0m")
}

func TestSessionTime(t *testing.T) {
	cases := map[string]string{
		"-5000":    "0s",
		"0":        "0s",
		"59999":    "59s",
		"60000":    "1m",
		"3599999":  "59m",
		"3600000":  "1h 0m",
		"4320000":  "1h 12m",
		"93784000": "26h 3m",
	}
	for ms, want := range cases {
		usage := plainLines(t, render(t, `{"cost": {"total_duration_ms": `+ms+`}}`))[1]
		assertEqual(t, ms+"ms", usage, bar+" [50%] • "+want+" • [90% / 10]")
	}
	assertEqual(t, "null drops the segment", plainLines(t, render(t, `{"cost": {"total_duration_ms": null}}`))[1], bar+" [50%] • [90% / 10]")
	assertContains(t, "light grey", render(t, `{"cost": {"total_duration_ms": 60000}}`), "\x1b[38;5;248m1m\x1b[0m")
}

func TestLinesChanged(t *testing.T) {
	both := render(t, `{"cost": {"total_lines_added": 156, "total_lines_removed": 23}}`)
	assertEqual(t, "both counts", plainLines(t, both)[1], bar+" [50%] • (+156 −23) • [90% / 10]")
	assertContains(t, "green added, red removed", both, "\x1b[38;5;248m(\x1b[38;5;108m+156 \x1b[38;5;167m−23\x1b[38;5;248m)\x1b[0m")

	one := render(t, `{"cost": {"total_lines_added": 5}}`)
	assertEqual(t, "one count is not enough", plainLines(t, one)[1], bar+" [50%] • [90% / 10]")
}

func TestCacheOutPair(t *testing.T) {
	for out, want := range map[string]string{"999": "999", "1000": "1k", "1999": "1k", "42000": "42k"} {
		usage := plainLines(t, render(t, `{"context_window": {"current_usage": {"output_tokens": `+out+`}}}`))[1]
		assertContains(t, out+" output tokens", usage, "[90% / "+want+"]")
	}
	noInput := `{"context_window": {"current_usage": {"input_tokens": 0, "cache_creation_input_tokens": 0, "cache_read_input_tokens": 0, "output_tokens": 5}}}`
	assertContains(t, "no input tokens leaves the cache share unknown", plainLines(t, render(t, noInput))[1], "[--% / 5]")
}
