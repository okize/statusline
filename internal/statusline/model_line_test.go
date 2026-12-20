package statusline

import (
	"fmt"
	"testing"
	"time"
)

func effortPayload(cwd string) string {
	return fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":10,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":10}},"effort":{"level":"xhigh"}}`, cwd)
}

// fastPayload adds fast_mode to an effort payload, so the [fast] badge renders
// next to the effort badge.
func fastPayload(cwd string, fast bool) string {
	return fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":10,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":10}},"effort":{"level":"medium"},"fast_mode":%t}`, cwd, fast)
}

func ratePayload(cwd string, pct int) string {
	return fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":10}},"rate_limits":{"five_hour":{"used_percentage":%d}}}`, cwd, pct)
}

// ratePayloadWithReset is ratePayload plus a resets_at, so the reset-time badge
// renders.
func ratePayloadWithReset(cwd string, pct int) string {
	return fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":10}},"rate_limits":{"five_hour":{"used_percentage":%d,"resets_at":1788000000}}}`, cwd, pct)
}

func TestModelColor(t *testing.T) {
	tmp := t.TempDir()
	out := run(t, contextPayload(tmp, 10), 0)
	assertContains(t, "model name is green", out, "\x1b[32mTest")
}

func TestEffortBadge(t *testing.T) {
	tmp := t.TempDir()
	out := run(t, effortPayload(tmp), 0)
	assertContains(t, "effort level bracketed after the model name", out,
		"\x1b[32mTest\x1b[0m \x1b[38;5;248m[\x1b[38;5;108mxhigh\x1b[38;5;248m]")

	out2 := stripANSI(run(t, contextPayload(tmp, 10), 0))
	assertNotContains(t, "no effort bracket when effort is absent", out2, "Test [")
}

// The [fast] badge mirrors the effort badge's shape — light-grey brackets
// around a muted fill — and sits right after the effort badge on line 1.
func TestFastBadge(t *testing.T) {
	tmp := t.TempDir()

	out := run(t, fastPayload(tmp, true), 0)
	assertContains(t, "fast badge follows the effort badge", stripANSI(out), "Test [medium] [fast]")
	assertContains(t, "fast badge has light-grey brackets and a muted fill", out,
		"\x1b[38;5;248m[\x1b[38;5;108mfast\x1b[38;5;248m]\x1b[0m")

	out2 := stripANSI(run(t, fastPayload(tmp, false), 0))
	assertNotContains(t, "no fast badge when fast_mode is false", out2, "[fast]")

	out3 := stripANSI(run(t, effortPayload(tmp), 0))
	assertNotContains(t, "no fast badge when fast_mode is absent", out3, "[fast]")
}

// fast_mode without an effort level still renders the badge after the model name.
func TestFastBadgeWithoutEffort(t *testing.T) {
	tmp := t.TempDir()
	payload := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":10,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":10}},"fast_mode":true}`, tmp)
	out := stripANSI(run(t, payload, 0))
	assertContains(t, "fast badge renders without an effort badge", out, "Test [fast]")
}

func TestRateLimitColors(t *testing.T) {
	tmp := t.TempDir()
	assertContains(t, "rate limit usage below 70% is blue", run(t, ratePayload(tmp, 8), 0), "\x1b[34m8% 5h")
	assertContains(t, "rate limit usage 70-84% is yellow", run(t, ratePayload(tmp, 75), 0), "\x1b[33m75% 5h")
	assertContains(t, "rate limit usage 85%+ is red", run(t, ratePayload(tmp, 90), 0), "\x1b[31m90% 5h")
}

// Exact 70 / 85 threshold boundaries for rate-limit color.
func TestRateLimitColorBoundaries(t *testing.T) {
	assertEqual(t, "69 is blue", rateLimitColor(69), blue)
	assertEqual(t, "70 is yellow", rateLimitColor(70), yellow)
	assertEqual(t, "84 is yellow", rateLimitColor(84), yellow)
	assertEqual(t, "85 is red", rateLimitColor(85), red)
}

// The reset time sits in a bracketed badge that mirrors the effort badge's
// shape — light-grey brackets around a muted fill — but in blue, and it does not
// take the usage color.
func TestResetTimeBadge(t *testing.T) {
	tmp := t.TempDir()
	out := run(t, layoutPayload(tmp), 0)

	// The label renders in the local zone, so derive the expected label rather
	// than hardcoding one machine's rendering.
	label := localTime(testResetEpoch, clockLayout)

	assertContains(t, "5h reset time is a bracketed blue badge", out,
		"\x1b[38;5;248m["+"\x1b[38;5;68m"+label+"\x1b[38;5;248m]\x1b[0m")
	assertNotContains(t, "reset time no longer wrapped in parens", stripANSI(out), "("+label+")")

	plain := stripANSI(out)
	assertContains(t, "5h window keeps its usage percent", plain, "24% 5h ["+label+"]")
	assertContains(t, "7d window keeps its usage percent", plain, "41% 7d [")

	// The badge stays blue even when usage pushes the percentage to red.
	hot := run(t, ratePayloadWithReset(tmp, 90), 0)
	assertContains(t, "red usage still gets a blue reset badge", hot, "\x1b[31m90% 5h")
	assertContains(t, "reset badge fill is blue regardless of usage color", hot, "\x1b[38;5;68m")
}

// Reset-time layouts, pinned via a UTC time.Time so the assertion is
// timezone-independent.
func TestResetLayout(t *testing.T) {
	ts := time.Date(2026, 4, 3, 17, 50, 0, 0, time.UTC)
	limits := rateLimits(&payload{})
	assertEqual(t, "5h layout", ts.Format(limits[0].resetLayout), "5:50 PM")
	assertEqual(t, "7d layout", ts.Format(limits[1].resetLayout), "4/3/26 5:50 PM")
}

func TestRateWindowResetTime(t *testing.T) {
	pinLocalUTC(t)
	pct, e := 18.0, jsonInt(testResetEpoch)
	window := func(i int, resetsAt *jsonInt) string {
		l := rateLimits(&payload{})[i]
		l.window = rateWindow{UsedPercentage: &pct, ResetsAt: resetsAt}
		return stripANSI(buildRateWindow(l))
	}

	assertEqual(t, "absent timestamp renders no badge", window(0, nil), "18% 5h")
	assertEqual(t, "5h reset formats as time only", window(0, &e), "18% 5h [10:40 AM]")
	assertEqual(t, "7d reset formats with date", window(1, &e), "18% 7d [8/29/26 10:40 AM]")
}

// Both windows render, each with its own reset badge and usage color, joined
// by a bullet. A 7d window alone still renders.
func TestBothRateWindowsWithResets(t *testing.T) {
	pinLocalUTC(t)
	tmp := t.TempDir()

	payload := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":10}},"rate_limits":{"five_hour":{"used_percentage":18,"resets_at":%d},"seven_day":{"used_percentage":90,"resets_at":%d}}}`,
		tmp, testResetEpoch, testResetEpoch)

	out := stripANSI(run(t, payload, 0))
	assertContains(t, "5h window with reset badge", out, "18% 5h [10:40 AM]")
	assertContains(t, "7d window with dated reset badge", out, "90% 7d [8/29/26 10:40 AM]")
	assertContains(t, "the two windows are bullet-joined", out, "5h [10:40 AM] • 90% 7d")

	colored := run(t, payload, 0)
	assertContains(t, "7d colors independently of 5h", colored, red+"90% 7d")

	only7d := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":10}},"rate_limits":{"seven_day":{"used_percentage":55}}}`, tmp)
	out = stripANSI(run(t, only7d, 0))
	assertContains(t, "7d renders without a 5h window", out, "Test • 55% 7d\n")
	assertNotContains(t, "no 5h segment when five_hour absent", out, "5h")
}

// The session cost ends line 1, after the model and any rate-limit windows.
func TestSessionCost(t *testing.T) {
	tmp := t.TempDir()

	lines := renderLines(t, costPayload(tmp, 0.42), 0)
	assertEqual(t, "cost follows the model on line 1", stripANSI(lines[0]), "Test • $0.42")
	assertNotContains(t, "cost leaves line 2", stripANSI(lines[1]), "$")

	withRate := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":10}},"rate_limits":{"seven_day":{"used_percentage":76}},"cost":{"total_cost_usd":13.23}}`, tmp)
	assertEqual(t, "cost follows the rate windows", stripANSI(renderLines(t, withRate, 0)[0]), "Test • 76% 7d • $13.23")

	out2 := stripANSI(renderLines(t, costPayload(tmp, 12.3456), 0)[0])
	assertEqual(t, "cost rounds to cents", out2, "Test • $12.35")

	out3 := stripANSI(run(t, cachePayload(tmp), 0))
	assertNotContains(t, "no cost segment when cost is absent", out3, "$0")

	out4 := run(t, costPayload(tmp, 0.42), 0)
	assertContains(t, "cost is white", out4, "\x1b[97m$0.42\x1b[0m")

	// null vs absent: an empty cost object (or a null total_cost_usd) also
	// drops the segment.
	empty := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":9000,"cache_read_input_tokens":90000,"output_tokens":10}},"cost":{"total_cost_usd":null}}`, tmp)
	out5 := stripANSI(run(t, empty, 0))
	assertNotContains(t, "no cost segment when total_cost_usd is null", out5, "$0")
	assertContains(t, "line 1 is the model alone", out5, "\nTest\n")
}
