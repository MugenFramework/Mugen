package resources

import "testing"

func TestSafeFileName(t *testing.T) {
	tests := []struct {
		in    string
		ok    bool
		want  string
	}{
		{"Rubeus.exe", true, "Rubeus.exe"},
		{"who.x64.o", true, "who.x64.o"},
		{"", false, ""},
		{".", false, ""},
		{"..", false, ""},
		{"../evil", false, ""},
		{`..\..\tmp\x`, false, ""},
		{"foo/bar", false, ""},
		{"foo\\bar", false, ""},
	}
	for _, tc := range tests {
		got, ok := SafeFileName(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("SafeFileName(%q) = %q, %v; want %q, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}