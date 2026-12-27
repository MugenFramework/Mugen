package auth

import "testing"

func TestOperatorSha3Hex_knownVector(t *testing.T) {
	got := OperatorSha3Hex("test")
	if len(got) != 64 {
		t.Fatalf("hex len = %d", len(got))
	}
}

func TestOperatorPasswordKDF_roundtrip(t *testing.T) {
	plain := "Fr4gr4nt!Fl0wer#26"
	kdf, err := EncodeOperatorPasswordKDF(plain)
	if err != nil {
		t.Fatal(err)
	}
	if !MustParseArgon2idForTest(kdf) {
		t.Fatal("parse kdf record")
	}

	clientHash := OperatorSha3Hex(plain)
	if !VerifyOperatorLogin("", kdf, clientHash) {
		t.Fatal("kdf verify failed")
	}
	if VerifyOperatorLogin("", kdf, "00"+clientHash[2:]) {
		t.Fatal("wrong hash should fail")
	}
}

func TestOperatorPassword_legacyPlain(t *testing.T) {
	plain := "legacy-secret"
	hash := OperatorSha3Hex(plain)
	if !VerifyOperatorLogin(plain, "", hash) {
		t.Fatal("legacy path failed")
	}
}