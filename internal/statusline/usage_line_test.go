package statusline

import (
	"fmt"
	"testing"
)

// usageGroupPayload: $23.12 session cost, +156 −23 lines, 99% cache hit, 528
// output tokens.
func usageGroupPayload(cwd string) string {
	return fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":500,"cache_creation_input_tokens":500,"cache_read_input_tokens":99000,"output_tokens":528}},"cost":{"total_cost_usd":23.12,"total_lines_added":156,"total_lines_removed":23}}`, cwd)
}

// promptCachePayload is contextPayload (50%) plus a prompt_cache object. The
// promptCache argument is spliced in raw, so a test can send any field mix,
// including null.
func promptCachePayload(cwd, promptCache string) string {
	return fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":10}},"prompt_cache":%s}`, cwd, promptCache)
}

// durationPayload is costPayload plus cost.total_duration_ms and both lines
// counts, so the session time renders before the lines changed.
func durationPayload(cwd, durationMS string) string {
	return fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":9000,"cache_read_input_tokens":90000,"output_tokens":10}},"cost":{"total_cost_usd":12.34,"total_duration_ms":%s,"total_lines_added":156,"total_lines_removed":23}}`, cwd, durationMS)
}

func TestContextBar(t *testing.T) {
	tmp := t.TempDir()

	out := stripANSI(run(t, contextPayload(tmp, 10), 0))
	assertContains(t, "bar renders 20 square segments", out, "■■■■■■■■■■■■■■■■■■■■")
	assertNotContains(t, "bar is not wider than 20 segments", out, "■■■■■■■■■■■■■■■■■■■■■")
	assertContains(t, "percentage bracketed after the bar", out, "■ [10%]")
	assertNotContains(t, "no Context label", out, "Context:")
	assertNotContains(t, "token fraction no longer shown", out, "/200k)")

	out2 := run(t, contextPayload(tmp, 10), 0)
	assertContains(t, "10% fills exactly 2 segments", out2, "\x1b[38;2;58;133;247m■\x1b[38;2;86;150;212m■\x1b[38;5;242m■")

	out3 := run(t, uninitPayload(tmp), 0)
	assertContains(t, "uninitialized bar is 20 dim segments", out3, "\x1b[38;5;242m■■■■■■■■■■■■■■■■■■■■")
	assertNotContains(t, "uninitialized bar is not wider than 20 segments", out3, "■■■■■■■■■■■■■■■■■■■■■")
}

// A percentage above 100 must clamp the fill to the bar width instead of
// indexing past the end of the gradient.
func TestContextBarClampsAbove100(t *testing.T) {
	tmp := t.TempDir()
	out := stripANSI(run(t, contextPayload(tmp, 150), 0))
	assertContains(t, "bar still renders 20 segments", out, "■■■■■■■■■■■■■■■■■■■■")
	assertNotContains(t, "bar does not exceed 20 segments", out, "■■■■■■■■■■■■■■■■■■■■■")
	assertContains(t, "percentage still shown", out, "[150%]")
}

func TestGradient(t *testing.T) {
	tmp := t.TempDir()
	out := run(t, contextPayload(tmp, 100), 0)
	assertContains(t, "gradient starts blue (truecolor)", out, "\x1b[38;2;58;133;247m■")
	assertContains(t, "gradient passes through yellow", out, "\x1b[38;2;255;255;0m■")
	assertContains(t, "gradient ends orange-red", out, "\x1b[38;2;237;106;44m■")
	assertNotContains(t, "gradient no longer emits xterm-256 codes", out, "\x1b[38;5;33m■")
}

// The bracketed percentage is light grey throughout, like the cache/out pair;
// the bar alone carries the gradient.
func TestPercentLabelColor(t *testing.T) {
	tmp := t.TempDir()
	for _, pct := range []int{3, 18, 42, 72, 91} {
		label := fmt.Sprintf("[%d%%]", pct)
		assertContains(t, label+" is light grey", run(t, contextPayload(tmp, pct), 0),
			"\x1b[38;5;248m"+label+"\x1b[0m")
	}
}

// When used_percentage is null/absent, the percentage comes from current_usage
// with the input-only formula.
func TestUsedPercentageFallback(t *testing.T) {
	tmp := t.TempDir()

	// 20000 + 5000 + 35000 = 60000 of 200000 -> 30%. output_tokens is excluded.
	payload := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"current_usage":{"input_tokens":20000,"cache_creation_input_tokens":5000,"cache_read_input_tokens":35000,"output_tokens":9999}}}`, tmp)
	out := stripANSI(run(t, payload, 0))
	assertContains(t, "percentage computed from current_usage", out, "[30%]")
	assertNotContains(t, "not the uninitialized skeleton", out, "[--%]")

	explicit := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":77,"current_usage":{"input_tokens":20000,"cache_creation_input_tokens":5000,"cache_read_input_tokens":35000,"output_tokens":10}}}`, tmp)
	assertContains(t, "explicit percentage is not overridden", stripANSI(run(t, explicit, 0)), "[77%]")
}

// A warm cache renders a bracketed badge after the context percentage, holding
// the clock time the cached prefix goes cold. The whole badge is light grey,
// like the percentage it follows and the cache/out pair.
func TestCacheBadgeWarm(t *testing.T) {
	pinLocalUTC(t)
	tmp := t.TempDir()
	warm := fmt.Sprintf(`{"warm":true,"caching_observed":true,"ttl":"5m","expires_at":%d,"hit_ratio":0.93}`, testResetEpoch)

	lines := renderLines(t, promptCachePayload(tmp, warm), 0)
	assertContains(t, "warm badge follows the context percentage", stripANSI(lines[1]), "[50%] [cache 10:40 AM]")
	assertContains(t, "warm badge is light grey", lines[1], "\x1b[38;5;248m[cache 10:40 AM]\x1b[0m")
	assertNotContains(t, "badge stays off the model line", stripANSI(lines[0]), "cache")

	float := fmt.Sprintf(`{"warm":true,"caching_observed":true,"expires_at":%d.0}`, testResetEpoch)
	assertContains(t, "float expires_at renders", stripANSI(renderLines(t, promptCachePayload(tmp, float), 0)[1]), "[cache 10:40 AM]")
}

// A cold cache keeps the badge, so the user sees that the next message pays to
// re-read the whole context. Same light grey as the warm badge.
func TestCacheBadgeCold(t *testing.T) {
	tmp := t.TempDir()
	cold := `{"warm":false,"caching_observed":true,"ttl":"5m","expires_at":null,"hit_ratio":0.93}`

	line2 := renderLines(t, promptCachePayload(tmp, cold), 0)[1]
	assertContains(t, "cold badge follows the context percentage", stripANSI(line2), "[50%] [cache cold]")
	assertContains(t, "cold badge is light grey", line2, "\x1b[38;5;248m[cache cold]\x1b[0m")

	noWarm := renderLines(t, promptCachePayload(tmp, `{"caching_observed":true}`), 0)[1]
	assertContains(t, "absent warm renders cold", stripANSI(noWarm), "[50%] [cache cold]")
}

// warm with no expires_at has no clock time to show, so the badge says warm.
func TestCacheBadgeWarmWithoutExpiry(t *testing.T) {
	tmp := t.TempDir()
	warm := `{"warm":true,"caching_observed":true,"expires_at":null}`

	line2 := renderLines(t, promptCachePayload(tmp, warm), 0)[1]
	assertContains(t, "warm badge without a time", stripANSI(line2), "[50%] [cache warm]")
	assertContains(t, "warm-without-time is light grey", line2, "\x1b[38;5;248m[cache warm]\x1b[0m")
}

// No badge when the session has never seen cache tokens (caching off, or a
// provider that doesn't report them) or before the first API response, when
// prompt_cache is absent or null. The percentage is then followed by the next
// segment's bullet.
func TestCacheBadgeOmitted(t *testing.T) {
	tmp := t.TempDir()

	cases := map[string]string{
		"caching_observed false":  promptCachePayload(tmp, `{"warm":false,"caching_observed":false,"expires_at":null}`),
		"caching_observed absent": promptCachePayload(tmp, `{"warm":true,"expires_at":1788000000}`),
		"prompt_cache null":       promptCachePayload(tmp, `null`),
		"prompt_cache absent":     contextPayload(tmp, 50),
	}
	for name, payload := range cases {
		line2 := stripANSI(renderLines(t, payload, 0)[1])
		assertNotContains(t, "no cache badge when "+name, line2, "cache")
		assertContains(t, "the percentage meets the next bullet when "+name, line2, "[50%] • [")
	}
}

// After /compact current_usage is null again (skeleton bar) while prompt_cache
// still describes the session; the badge follows the [--%] placeholder.
func TestCacheBadgeOnSkeleton(t *testing.T) {
	tmp := t.TempDir()
	payload := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":0},"prompt_cache":{"warm":false,"caching_observed":true,"expires_at":null}}`, tmp)

	line2 := stripANSI(renderLines(t, payload, 0)[1])
	assertContains(t, "badge follows the skeleton percentage", line2, "[--%] [cache cold]")
}

func TestFormatDuration(t *testing.T) {
	cases := []struct {
		ms   int64
		want string
	}{
		{-5000, "0s"},
		{0, "0s"},
		{45000, "45s"},
		{59999, "59s"},
		{60000, "1m"},
		{754000, "12m"},
		{3599999, "59m"},
		{3600000, "1h 0m"},
		{4320000, "1h 12m"},
		{93784000, "26h 3m"},
	}
	for _, c := range cases {
		assertEqual(t, fmt.Sprintf("formatDuration(%d)", c.ms), formatDuration(c.ms), c.want)
	}
}

// The session's wall-clock time is its own light-grey segment right after the
// context percentage: `[50%] • 1h 12m • (+156 −23) • [...]`.
func TestSessionTime(t *testing.T) {
	tmp := t.TempDir()

	line2 := stripANSI(renderLines(t, durationPayload(tmp, "4320000"), 0)[1])
	assertContains(t, "session time sits between context and lines", line2, "[50%] • 1h 12m • (+156 −23) • [90% / 10]")

	colored := run(t, durationPayload(tmp, "4320000"), 0)
	assertContains(t, "session time is light grey", colored, "\x1b[38;5;248m1h 12m\x1b[0m")

	assertContains(t, "float duration renders", stripANSI(run(t, durationPayload(tmp, "4320000.0"), 0)), "[50%] • 1h 12m •")

	assertContains(t, "null duration drops the segment", stripANSI(run(t, durationPayload(tmp, "null"), 0)), "[50%] • (+156 −23) •")
}

// The session time does not depend on a cost figure.
func TestSessionTimeWithoutCost(t *testing.T) {
	tmp := t.TempDir()
	payload := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":9000,"cache_read_input_tokens":90000,"output_tokens":10}},"cost":{"total_duration_ms":754000}}`, tmp)

	lines := renderLines(t, payload, 0)
	assertEqual(t, "line 1 has no cost", stripANSI(lines[0]), "Test")
	assertContains(t, "session time follows the context percentage", stripANSI(lines[1]), "[50%] • 12m • [90% / 10]")
}

// Without a session time, line 2's area after the context bar is two
// segments: lines changed, and a bracketed cache/out pair joined by " / ". The
// cost sits on line 1. No pipes anywhere.
func TestUsageGroup(t *testing.T) {
	tmp := t.TempDir()

	lines := renderLines(t, usageGroupPayload(tmp), 0)
	assertEqual(t, "cost follows the model on line 1", stripANSI(lines[0]), "Test • $23.12")
	assertContains(t, "full usage area matches the target shape", stripANSI(lines[1]), "[50%] • (+156 −23) • [99% / 528]")

	out := stripANSI(run(t, usageGroupPayload(tmp), 0))
	assertNotContains(t, "Cache label is gone", out, "Cache:")
	assertNotContains(t, "Out label is gone", out, "Out:")

	colored := run(t, usageGroupPayload(tmp), 0)
	assertContains(t, "cost is white", colored, "\x1b[97m$23.12\x1b[0m")
	assertContains(t, "added lines are mutedGreen", colored, "\x1b[38;5;108m+156")
	assertContains(t, "removed lines are mutedRed", colored, "\x1b[38;5;167m−23")
}

// Without lines data the group drops the (+N −M) part; without cost it drops
// the dollar amount too.
func TestUsageGroupPartsDropCleanly(t *testing.T) {
	tmp := t.TempDir()

	out := stripANSI(renderLines(t, costPayload(tmp, 0.42), 0)[1])
	assertContains(t, "no lines segment without lines data", out, "[50%] • [90% / 10]")

	// one lines field alone is not enough — the part needs both
	half := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":9000,"cache_read_input_tokens":90000,"output_tokens":10}},"cost":{"total_cost_usd":0.42,"total_lines_added":5}}`, tmp)
	outHalf := stripANSI(renderLines(t, half, 0)[1])
	assertContains(t, "no lines segment when total_lines_removed is absent", outHalf, "[50%] • [90% / 10]")

	out2 := stripANSI(run(t, cachePayload(tmp), 0))
	assertContains(t, "bare group without cost data", out2, "[50%] • [90% / 10]")
	assertNotContains(t, "no dollar sign without cost data", out2, "$")

	big := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":42000}}}`, tmp)
	assertContains(t, "out keeps the k abbreviation", stripANSI(run(t, big, 0)), "/ 42k]")
}

// The skeleton keeps the group shape with placeholders.
func TestUsageGroupSkeleton(t *testing.T) {
	tmp := t.TempDir()
	out := stripANSI(run(t, uninitPayload(tmp), 0))
	assertContains(t, "skeleton rate placeholders follow the model", out, "Test • --% 5h • --% 7d\n")
	assertContains(t, "skeleton group holds placeholders", out, "[--%] • [--% / --]")
}

func TestCacheHitRate(t *testing.T) {
	tmp := t.TempDir()
	out := run(t, cachePayload(tmp), 0)
	assertContains(t, "cache hit rate computed from current_usage", out, "[90% /")
	assertNotContains(t, "In tokens no longer shown", out, "In:")
	assertNotContains(t, "no placeholders once usage data arrives", out, "--%")
}

func TestFormatTokens(t *testing.T) {
	assertEqual(t, "zero", formatTokens(0), "0")
	assertEqual(t, "below 1000 renders raw", formatTokens(999), "999")
	assertEqual(t, "exactly 1000 renders as 1k", formatTokens(1000), "1k")
	assertEqual(t, "truncates toward zero", formatTokens(1999), "1k")
	assertEqual(t, "large count", formatTokens(42000), "42k")

	tmp := t.TempDir()
	payload := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":42000}}}`, tmp)
	assertContains(t, "out part uses the abbreviated form", stripANSI(run(t, payload, 0)), "/ 42k]")
}
