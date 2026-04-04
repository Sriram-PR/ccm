package cmd

import "testing"

func TestFormatTokens(t *testing.T) {
	tests := []struct {
		input int64
		want  string
	}{
		{0, "0"},
		{1, "1"},
		{999, "999"},
		{1_000, "1.0K"},
		{1_500, "1.5K"},
		{10_000, "10.0K"},
		{999_999, "1000.0K"},
		{1_000_000, "1.0M"},
		{5_200_000, "5.2M"},
		{100_000_000, "100.0M"},
	}
	for _, tt := range tests {
		got := formatTokens(tt.input)
		if got != tt.want {
			t.Errorf("formatTokens(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
