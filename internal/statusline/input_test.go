package statusline

import "testing"

// An integer field that arrives as a float, such as 200000.0, renders the
// same as the integer, rather than failing the decode and blanking the line.
func TestFloatsInIntegerFields(t *testing.T) {
	ints := render(t, `{
	  "context_window": {"context_window_size": 200000, "used_percentage": null,
	    "current_usage": {"input_tokens": 1000, "cache_creation_input_tokens": 9000,
	                      "cache_read_input_tokens": 90000, "output_tokens": 1000}},
	  "rate_limits": {"five_hour": {"used_percentage": 18, "resets_at": 1788000000},
	                  "seven_day": {"used_percentage": 55, "resets_at": 1788400000}},
	  "prompt_cache": {"warm": true, "caching_observed": true, "expires_at": 1788000000},
	  "cost": {"total_duration_ms": 4320000, "total_lines_added": 156, "total_lines_removed": 23},
	  "pr": {"number": 123}
	}`)
	floats := render(t, `{
	  "context_window": {"context_window_size": 200000.0, "used_percentage": null,
	    "current_usage": {"input_tokens": 1000.0, "cache_creation_input_tokens": 9000.0,
	                      "cache_read_input_tokens": 90000.0, "output_tokens": 1000.0}},
	  "rate_limits": {"five_hour": {"used_percentage": 18, "resets_at": 1788000000.0},
	                  "seven_day": {"used_percentage": 55, "resets_at": 1788400000.0}},
	  "prompt_cache": {"warm": true, "caching_observed": true, "expires_at": 1788000000.0},
	  "cost": {"total_duration_ms": 4320000.0, "total_lines_added": 156.0, "total_lines_removed": 23.0},
	  "pr": {"number": 123.0}
	}`)
	assertEqual(t, "floats render as integers", floats, ints)
}
