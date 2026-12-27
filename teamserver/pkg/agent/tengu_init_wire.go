package agent

import "Mugen/pkg/common/parser"

// TenguInitWireEncrypted prefixes ChaCha20-stream–protected INIT bodies after the 12-byte agent header.
const TenguInitWireEncrypted byte = 0x01

// TenguOpenInitBody decrypts INIT when prefixed with TenguInitWireEncrypted; cleartext passes through.
func TenguOpenInitBody(psk []byte, p *parser.Parser) (*parser.Parser, bool) {
	if p == nil {
		return nil, false
	}
	raw := p.Buffer()
	if len(psk) != 32 || len(raw) < 1+12 || raw[0] != TenguInitWireEncrypted {
		return p, true
	}
	return TenguDecrypt(psk, parser.NewParser(raw[1:]))
}

// TenguSealInitBody encrypts an INIT inner body for tests and builders.
func TenguSealInitBody(psk, plaintext []byte) ([]byte, error) {
	enc, err := TenguEncrypt(psk, plaintext)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, 1+len(enc))
	out = append(out, TenguInitWireEncrypted)
	out = append(out, enc...)
	return out, nil
}