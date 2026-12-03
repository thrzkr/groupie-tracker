package models

import "testing"

func TestFormatDate(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"10-02-1996", "10th February, 1996"},
		{"01-01-2001", "1st January, 2001"},
		{"22-11-2026", "22nd November, 2026"},
		{"23-05-2018", "23rd May, 2018"},
		{"14-12-1973", "14th December, 1973"},
		{"*23-08-2019", "23rd August, 2019"},
		{"invalid", "invalid"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			if got := FormatDate(test.input); got != test.want {
				t.Errorf("FormatDate(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

func TestFormatLocation(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"north_carolina-usa", "North Carolina, USA"},
		{"new_york-usa", "New York, USA"},
		{"london-united_kingdom", "London, United Kingdom"},
		{"france", "France"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			if got := FormatLocation(test.input); got != test.want {
				t.Errorf("FormatLocation(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}
