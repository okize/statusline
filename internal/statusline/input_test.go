package statusline

import (
	"fmt"
	"testing"
)

// A JSON number can arrive as a float in an integer-ish field. The status line
// must still render when e.g. context_window_size or pr.number arrives as
// 200000.0 / 123.0.
func TestTolerantNumericJSON(t *testing.T) {
	tmp := t.TempDir()
	payload := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000.0,"used_percentage":50,"current_usage":{"input_tokens":1000.0,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":10.0}},"pr":{"number":123.0}}`, tmp)
	out := run(t, payload, 0)
	assertContains(t, "renders model despite float-typed int fields", out, "Test")
	assertContains(t, "renders PR number from a float value", out, "PR #123")
}

// thinking.enabled is ignored on purpose: a [thinking] badge was removed because
// extended thinking is on for every one of this user's sessions, so it carried no
// signal. The field must not render anything, even when true.
func TestThinkingFieldIgnored(t *testing.T) {
	tmp := t.TempDir()
	payload := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":10,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":10}},"effort":{"level":"medium"},"fast_mode":true,"thinking":{"enabled":true}}`, tmp)
	out := stripANSI(run(t, payload, 0))
	assertNotContains(t, "no thinking badge even when thinking.enabled is true", out, "[thinking]")
	assertContains(t, "effort and fast badges still render", out, "Test [medium] [fast]\n")
}
