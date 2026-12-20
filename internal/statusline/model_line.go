package statusline

import (
	"fmt"
	"math"
	"strconv"
)

// buildModelLine is line 1: the model name with its badges, the rate-limit
// windows, and the session cost.
func buildModelLine(in *payload) string {
	return joinSegments(buildModelName(in), buildRateWindows(in), buildSessionCost(in))
}

// buildModelName is the model name followed by the [effort] badge (when the
// model supports effort) and the [fast] badge (when fast mode is on).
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

// rateLimits lists the windows in display order. The 5h window resets within
// the day, so its reset time needs no date; the 7d one does.
func rateLimits(in *payload) []rateLimit {
	return []rateLimit{
		{"5h", clockLayout, in.RateLimits.FiveHour},
		{"7d", "1/2/06 " + clockLayout, in.RateLimits.SevenDay},
	}
}

// buildRateWindows is one segment per reported window. API-key users never
// get rate data, so they see no windows. Before the first API call nobody has
// it yet, so "--%" placeholders hold the place.
func buildRateWindows(in *payload) string {
	limits := rateLimits(in)
	var segments []string
	for _, l := range limits {
		if l.window.UsedPercentage != nil {
			segments = append(segments, buildRateWindow(l))
		}
	}
	if len(segments) == 0 && !in.ContextWindow.CurrentUsage.reported() {
		for _, l := range limits {
			segments = append(segments, paint(lightGrey, "--% "+l.label))
		}
	}
	return joinSegments(segments...)
}

// buildRateWindow is "18% 5h", colored by usage, then the reset time in a
// blue badge when Claude Code sent one. The percentage rounds half to even,
// as printf "%.0f" did; the context percentage truncates instead.
func buildRateWindow(l rateLimit) string {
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
