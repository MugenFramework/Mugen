package certs

import "testing"

func TestFingerprintMatch(t *testing.T) {
	t.Parallel()
	exp := "AA:BB:CC:DD:EE:FF:00:11:22:33:44:55:66:77:88:99:AA:BB:CC:DD:EE:FF:00:11:22:33:44:55:66:77:88:99"
	if !FingerprintMatch("aa:bb:cc:dd:ee:ff:00:11:22:33:44:55:66:77:88:99:aa:bb:cc:dd:ee:ff:00:11:22:33:44:55:66:77:88:99", exp) {
		t.Fatal("case insensitive match")
	}
	if FingerprintMatch("AA:BB:00", exp) {
		t.Fatal("wrong pin should fail")
	}
	if !FingerprintMatch("anything", "") {
		t.Fatal("empty expected accepts any")
	}
}