package statusline

import (
	"strconv"
	"strings"
)

// buildUsageLine is line 2: the context gauge, the session time, the lines
// changed, and the cache/out pair.
func buildUsageLine(in *payload) string {
	return joinSegments(buildContextGauge(in), buildSessionTime(in), buildLinesChanged(in), buildCacheOutPair(in))
}

// contextGradient is the context bar: one segment per entry, a smooth
// blue -> yellow -> orange ramp (the gradient-string demo across #3a85f7,
// yellow, orange, #ed6a2c). Truecolor, so the ramp does not band into xterm-256
// steps. The fill reveals it; it never shifts with the percentage.
var contextGradient = [...][3]int{
	{58, 133, 247}, {86, 150, 212}, {114, 168, 176}, {142, 185, 141},
	{171, 203, 106}, {199, 220, 71}, {227, 238, 35}, {255, 255, 0},
	{255, 240, 0}, {255, 225, 0}, {255, 210, 0}, {255, 195, 0},
	{255, 180, 0}, {255, 165, 0}, {252, 155, 7}, {249, 145, 15},
	{246, 136, 22}, {243, 126, 29}, {240, 116, 37}, {237, 106, 44},
}

func buildContextGauge(in *payload) string {
	gauge := buildContextBar(in)
	if cache := buildCacheBadge(in); cache != "" {
		gauge += " " + cache
	}
	return gauge
}

// buildContextBar renders a dim skeleton with a [--%] label until usage is
// reported.
func buildContextBar(in *payload) string {
	if !in.ContextWindow.CurrentUsage.reported() {
		return paint(dimGrey, strings.Repeat("■", len(contextGradient))) + " " + badge("--%")
	}
	pct := contextPercent(in)
	filled := min(pct*len(contextGradient)/100, len(contextGradient))
	var bar strings.Builder
	for i, c := range contextGradient {
		if i < filled {
			bar.WriteString(fgRGB(c) + "■")
		} else {
			bar.WriteString(dimGrey + "■")
		}
	}
	return bar.String() + reset + " " + badge(strconv.Itoa(pct)+"%")
}

// contextPercent is Claude Code's used_percentage, truncated as bash's
// ${pct%.*} did. used_percentage can still be null after usage arrives; the
// percentage then comes from the tokens in context.
func contextPercent(in *payload) int {
	cw := in.ContextWindow
	pct := int(cw.UsedPercentage)
	if tokens := cw.CurrentUsage.contextTokens(); pct <= 0 && tokens > 0 && cw.ContextWindowSize > 0 {
		pct = int(tokens * 100 / int64(cw.ContextWindowSize))
	}
	return pct
}

// buildCacheBadge is [cache 3:42 PM] while the prompt cache is warm, holding
// the time it goes cold, and [cache cold] after. Claude Code re-runs the
// status line at expires_at, so going cold needs no timer here. There is no
// badge until Claude Code has seen cache tokens in the session.
func buildCacheBadge(in *payload) string {
	pc := in.PromptCache
	if !pc.CachingObserved {
		return ""
	}
	state := "cold"
	if pc.Warm {
		state = "warm"
		if pc.ExpiresAt != nil {
			state = localTime(int64(*pc.ExpiresAt), clockLayout)
		}
	}
	return badge("cache " + state)
}

// buildSessionTime is the session's wall-clock time.
func buildSessionTime(in *payload) string {
	if in.Cost.TotalDurationMS == nil {
		return ""
	}
	return paint(lightGrey, formatDuration(int64(*in.Cost.TotalDurationMS)))
}

// formatDuration uses the coarsest useful unit: "45s", "12m", "1h 12m". Each
// unit truncates.
func formatDuration(ms int64) string {
	secs := max(ms, 0) / 1000
	switch {
	case secs < 60:
		return strconv.FormatInt(secs, 10) + "s"
	case secs < 3600:
		return strconv.FormatInt(secs/60, 10) + "m"
	}
	return strconv.FormatInt(secs/3600, 10) + "h " + strconv.FormatInt(secs%3600/60, 10) + "m"
}

// buildLinesChanged is "(+156 −23)" for the whole session. It needs both
// counts.
func buildLinesChanged(in *payload) string {
	added, removed := in.Cost.TotalLinesAdded, in.Cost.TotalLinesRemoved
	if added == nil || removed == nil {
		return ""
	}
	return lightGrey + "(" + mutedGreen + "+" + added.String() + " " + mutedRed + "−" + removed.String() + lightGrey + ")" + reset
}

// buildCacheOutPair is [99% / 528]: the share of the latest call's input read
// from the cache, and that call's output tokens. "--" holds each place until
// there is data.
func buildCacheOutPair(in *payload) string {
	u := in.ContextWindow.CurrentUsage
	cache, out := "--%", "--"
	if total := u.contextTokens(); total > 0 {
		cache = strconv.FormatInt(int64(u.CacheReadInputTokens)*100/total, 10) + "%"
	}
	if u.reported() {
		out = formatTokens(int64(u.OutputTokens))
	}
	return badge(cache + " / " + out)
}

// formatTokens abbreviates thousands, truncating: 42999 -> "42k".
func formatTokens(t int64) string {
	if t >= 1000 {
		return strconv.FormatInt(t/1000, 10) + "k"
	}
	return strconv.FormatInt(t, 10)
}
