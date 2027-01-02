package agent

import "testing"

func TestSessionProtocolCompatClass(t *testing.T) {
	cases := []struct {
		wire string
		want SessionProtocolCompat
	}{
		{"", SessionProtocolLegacy},
		{"1", SessionProtocolSupported},
		{"0", SessionProtocolSupported},
		{"2", SessionProtocolNewerThanServer},
		{"v1", SessionProtocolInvalid},
	}
	for _, tc := range cases {
		if got := SessionProtocolCompatClass(tc.wire); got != tc.want {
			t.Fatalf("wire %q: got %v want %v", tc.wire, got, tc.want)
		}
	}
}