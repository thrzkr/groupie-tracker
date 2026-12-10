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

func TestConcerts(t *testing.T) {
	relation := Relation{DatesLocations: map[string][]string{
		"osaka-japan":         {"28-01-2020", "*05-12-2019"},
		"dunedin-new_zealand": {"10-02-2020"},
		"london-uk":           {"28-01-2020"},
	}}

	want := []Concert{
		{"osaka-japan", "*05-12-2019"},
		{"london-uk", "28-01-2020"},
		{"osaka-japan", "28-01-2020"},
		{"dunedin-new_zealand", "10-02-2020"},
	}

	got := Concerts(relation)
	if len(got) != len(want) {
		t.Fatalf("Concerts() returned %d concerts, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Concerts()[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}
