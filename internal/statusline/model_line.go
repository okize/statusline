package statusline

import (
	"fmt"
	"math"
	"strconv"
)

func buildModelLine(in *payload) string {
	return joinSegments(buildModelName(in), buildRateWindows(in), buildSessionCost(in))
}

func buildModelName(in *payload) string {
	s := paint(green, in.Model.DisplayName)
	if in.Effort.Level != "" {
		s += " " + filledBadge(in.Effort.Level, mutedGreen)
	}
	if in.FastMode {
		s += " " + filledBadge("fast", mutedGreen)
	}
	return s
}

type rateLimit struct {
	label       string
	resetLayout string
	window      rateWindow
}

// rateLimits lists the windows in display order. A 5h window resets within the
// day, so its reset time needs no date; a 7d one does.
func rateLimits(in *payload) []rateLimit {
	return []rateLimit{
		{"5h", clockLayout, in.RateLimits.FiveHour},
		{"7d", "1/2/06 " + clockLayout, in.RateLimits.SevenDay},
	}
}

// buildRateWindows shows the windows Claude Code reported. API-key users never
// get rate data, so they see none. Before the first API call nobody has it
// yet, so placeholders hold the place.
func buildRateWindows(in *payload) string {
	var windows, placeholders []string
	for _, l := range rateLimits(in) {
		windows = append(windows, buildRateWindow(l))
		placeholders = append(placeholders, paint(lightGrey, "--% "+l.label))
	}
	if s := joinSegments(windows...); s != "" || in.ContextWindow.CurrentUsage.reported() {
		return s
	}
	return joinSegments(placeholders...)
}

// buildRateWindow rounds half to even, as printf "%.0f" did; the context
// percentage truncates instead.
func buildRateWindow(l rateLimit) string {
	if l.window.UsedPercentage == nil {
		return ""
	}
	pct := int(math.RoundToEven(*l.window.UsedPercentage))
	s := paint(rateLimitColor(pct), strconv.Itoa(pct)+"% "+l.label)
	if l.window.ResetsAt != nil {
		s += " " + filledBadge(localTime(int64(*l.window.ResetsAt), l.resetLayout), mutedBlue)
	}
	return s
}

func rateLimitColor(pct int) string {
	switch {
	case pct < 70:
		return blue
	case pct < 85:
		return yellow
	}
	return red
}

func buildSessionCost(in *payload) string {
	if in.Cost.TotalCostUSD == nil {
		return ""
	}
	return paint(white, fmt.Sprintf("$%.2f", *in.Cost.TotalCostUSD))
}
