package builder

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestValidateShellcodeLayout(t *testing.T) {
	stub := bytes.Repeat([]byte{0x90}, 64)
	core := []byte{'M', 'Z'}
	core = append(core, bytes.Repeat([]byte{0}, 0x80)...)
	binary.LittleEndian.PutUint32(core[0x3C:], 0x40)
	copy(core[0x40:], []byte("PE\x00\x00"))
	core = core[:0x48]
	combined := append(append([]byte{}, stub...), core...)

	lay, err := ValidateShellcodeLayout(combined, 64)
	if err != nil {
		t.Fatal(err)
	}
	if lay.StubBytes != 64 || lay.CoreBytes != len(core) || lay.PEOffset != 64 {
		t.Fatalf("layout: %+v", lay)
	}
}

func TestValidateShellcodeLayoutRejectsGap(t *testing.T) {
	stub := bytes.Repeat([]byte{0x90}, 64)
	combined := append(stub, 0x00, 'M', 'Z')
	_, err := ValidateShellcodeLayout(combined, 64)
	if err == nil {
		t.Fatal("expected mismatch error")
	}
}

func TestSplitShellcodeUsesRealStubSize(t *testing.T) {
	stub, err := LoadArtifactShellcodeStub(ARCHITECTURE_X64, "default")
	if err != nil {
		t.Fatal(err)
	}
	fakeCore := []byte{'M', 'Z'}
	fakeCore = append(fakeCore, bytes.Repeat([]byte{0}, 0x80)...)
	binary.LittleEndian.PutUint32(fakeCore[0x3C:], 0x40)
	copy(fakeCore[0x40:], []byte("PE\x00\x00"))
	fakeCore = fakeCore[:0x48]
	combined := append(stub, fakeCore...)

	s, c, err := SplitShellcode(combined, len(stub))
	if err != nil {
		t.Fatal(err)
	}
	if len(s) != len(stub) || !bytes.Equal(s, stub) {
		t.Fatalf("stub len %d", len(s))
	}
	if len(c) != len(fakeCore) {
		t.Fatalf("core len %d", len(c))
	}
}