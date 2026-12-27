package agent

import "testing"

func FuzzParseHeader(f *testing.F) {
	// minimal BE header: size=16, magic, agent id
	f.Add([]byte{0, 0, 0, 16, 0xde, 0xad, 0xbe, 0xef, 0, 0, 0, 0, 0x01, 0x02, 0x03, 0x04})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 2<<20 {
			return
		}
		_, _ = ParseHeader(data)
	})
}