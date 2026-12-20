package statusline

import (
	"encoding/json"
	"strconv"
)

// payload mirrors the stdin JSON from Claude Code
// (https://code.claude.com/docs/en/statusline). encoding/json leaves a
// non-pointer field at its zero value when the key is absent or null, so a
// field is a pointer only where a segment must tell "absent" from zero.
type payload struct {
	Model struct {
		DisplayName string `json:"display_name"`
	} `json:"model"`
	Effort struct {
		Level string `json:"level"` // absent when the model has no effort parameter
	} `json:"effort"`
	FastMode bool `json:"fast_mode"`
	Cost     struct {
		TotalCostUSD      *float64 `json:"total_cost_usd"`
		TotalDurationMS   *jsonInt `json:"total_duration_ms"`
		TotalLinesAdded   *jsonInt `json:"total_lines_added"`
		TotalLinesRemoved *jsonInt `json:"total_lines_removed"`
	} `json:"cost"`
	PromptCache struct {
		CachingObserved bool     `json:"caching_observed"`
		Warm            bool     `json:"warm"`
		ExpiresAt       *jsonInt `json:"expires_at"` // epoch seconds
	} `json:"prompt_cache"`
	Workspace struct {
		CurrentDir  string `json:"current_dir"`
		GitWorktree string `json:"git_worktree"`
	} `json:"workspace"`
	ContextWindow struct {
		ContextWindowSize jsonInt `json:"context_window_size"`
		UsedPercentage    float64 `json:"used_percentage"`
		CurrentUsage      usage   `json:"current_usage"`
	} `json:"context_window"`
	RateLimits struct {
		FiveHour rateWindow `json:"five_hour"`
		SevenDay rateWindow `json:"seven_day"`
	} `json:"rate_limits"`
	PR struct {
		Number      *jsonInt `json:"number"`
		URL         string   `json:"url"`
		ReviewState string   `json:"review_state"`
	} `json:"pr"`
	Worktree struct {
		Name *string `json:"name"`
	} `json:"worktree"`
}

// usage is context_window.current_usage: the token counts of the most recent
// API call. Claude Code sends null before the first call and again after
// /compact.
type usage struct {
	InputTokens              jsonInt `json:"input_tokens"`
	CacheCreationInputTokens jsonInt `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     jsonInt `json:"cache_read_input_tokens"`
	OutputTokens             jsonInt `json:"output_tokens"`
}

// rateWindow is one rate_limits window. Each window appears only for Pro/Max
// subscribers, after the first API response.
type rateWindow struct {
	UsedPercentage *float64 `json:"used_percentage"`
	ResetsAt       *jsonInt `json:"resets_at"` // epoch seconds
}

// jsonInt is an integer field that also accepts a float such as 200000.0, so
// one oddly typed value cannot fail the decode and blank the status line.
type jsonInt int64

func (n *jsonInt) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	var f float64
	if err := json.Unmarshal(b, &f); err != nil {
		return err
	}
	*n = jsonInt(f)
	return nil
}

func (n jsonInt) String() string { return strconv.FormatInt(int64(n), 10) }

func parseInput(data []byte) (*payload, error) {
	in := &payload{}
	in.ContextWindow.ContextWindowSize = 200000 // kept when the key is absent or null
	if err := json.Unmarshal(data, in); err != nil {
		return nil, err
	}
	return in, nil
}

// reported is false while current_usage is null. Null decodes to all zeros, so
// an explicit all-zero object reads as not reported too.
func (u usage) reported() bool {
	return u.InputTokens != 0 || u.CacheCreationInputTokens != 0 || u.CacheReadInputTokens != 0 || u.OutputTokens != 0
}

// contextTokens counts what fills the context window: all input, cached or
// not, and no output. Claude Code's used_percentage uses the same formula.
func (u usage) contextTokens() int64 {
	return int64(u.InputTokens + u.CacheCreationInputTokens + u.CacheReadInputTokens)
}

// worktreeName is jq's `worktree.name // workspace.git_worktree`: an empty
// worktree.name still wins; only an absent or null one falls back.
func (in *payload) worktreeName() string {
	if in.Worktree.Name != nil {
		return *in.Worktree.Name
	}
	return in.Workspace.GitWorktree
}
