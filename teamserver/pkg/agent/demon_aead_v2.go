package agent

import (
	"fmt"

	"Mugen/pkg/common/parser"
)

// DemonDecryptInbound upgrades the session when the body starts with AEAD v2 (0x02).
func DemonDecryptInbound(a *Agent, p *parser.Parser) (*parser.Parser, bool) {
	if a == nil || len(a.Encryption.AESKey) != 32 {
		return nil, false
	}
	raw := p.Buffer()
	if len(raw) == 0 || raw[0] != TenguFrameAEADv2 {
		return nil, false
	}
	pt, seq, ok := TenguAEADv2Open(a.Encryption.AESKey, raw)
	if !ok {
		return nil, false
	}
	if seq <= a.DemonRecvSeq {
		return nil, false
	}
	a.DemonRecvSeq = seq
	a.DemonUsesAEAD = true
	return parser.NewParser(pt), true
}

// DemonEncryptOutbound seals payloads when the Demon session uses AEAD v2.
func DemonEncryptOutbound(a *Agent, plaintext []byte) ([]byte, error) {
	if a == nil || !a.DemonUsesAEAD {
		return plaintext, nil
	}
	if len(a.Encryption.AESKey) != 32 {
		return nil, fmt.Errorf("demon aead: need 32-byte session key")
	}
	a.DemonSendSeq++
	return TenguAEADv2Seal(a.Encryption.AESKey, a.DemonSendSeq, plaintext)
}

// DemonWriteJobResponse builds legacy or AEAD-wrapped job bytes for HTTP/S handlers.
func DemonWriteJobResponse(a *Agent, jobs []Job) ([]byte, error) {
	if a == nil {
		return nil, fmt.Errorf("demon job response: nil agent")
	}
	if a.DemonUsesAEAD {
		plain := BuildPayloadMessagePlain(jobs)
		return DemonEncryptOutbound(a, plain)
	}
	return BuildPayloadMessage(jobs, a.Encryption.AESKey, a.Encryption.AESIv), nil
}