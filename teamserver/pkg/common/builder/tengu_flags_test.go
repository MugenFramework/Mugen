package builder

import (
	"strings"
	"testing"
)

func TestTenguExtraCflags_AEAD(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"true":  " -DTENGU_AEAD_V2=1",
		"TRUE":  " -DTENGU_AEAD_V2=1",
		"1":     " -DTENGU_AEAD_V2=1",
		"yes":   " -DTENGU_AEAD_V2=1",
		"on":    " -DTENGU_AEAD_V2=1",
		"false": "",
		"":      "",
	}
	for in, want := range cases {
		got := tenguExtraCflags(map[string]interface{}{"TenguAeadV2": in})
		if got != want {
			t.Errorf("TenguAeadV2=%q: got %q want %q", in, got, want)
		}
	}
	if got := tenguExtraCflags(map[string]interface{}{}); got != "" {
		t.Fatalf("missing key: got %q", got)
	}
	if got := tenguExtraCflags(map[string]interface{}{"TenguEncryptInitResponse": "true"}); got == "" || !strings.Contains(got, "TENGU_ENCRYPT_INIT_RSP") {
		t.Fatalf("init rsp flags: %q", got)
	}
}