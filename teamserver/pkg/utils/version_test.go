package utils

import "testing"

func TestVersionAtLeast(t *testing.T) {
	t.Parallel()
	cases := []struct {
		client, min string
		want        bool
	}{
		{"", "", true},
		{"0.3.0", "", true},
		{"", "0.3.0", false},
		{"0.3.0", "0.3.0", true},
		{"0.3.1", "0.3.0", true},
		{"0.2.9", "0.3.0", false},
		{"0.3.0-dev", "0.3.0", true},
		{"0.2", "0.2.0", true},
		{"bogus", "0.3.0", false},
	}
	for _, tc := range cases {
		got := VersionAtLeast(tc.client, tc.min)
		if got != tc.want {
			t.Errorf("VersionAtLeast(%q, %q) = %v, want %v", tc.client, tc.min, got, tc.want)
		}
	}
}