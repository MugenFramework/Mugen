package handlers

import (
	"fmt"
	"io"
)

// MaxAgentHTTPBodyBytes caps agent callback POST bodies on HTTP/HTTPS and external C2 routes.
const MaxAgentHTTPBodyBytes = 16 << 20 // 16 MiB

// MaxDoHRequestBodyBytes follows typical DNS-over-HTTPS wire limits (RFC 8484).
const MaxDoHRequestBodyBytes = 64 << 10 // 64 KiB

func readBodyLimited(r io.Reader, max int64) ([]byte, error) {
	limited := io.LimitReader(r, max+1)
	b, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, fmt.Errorf("body exceeds %d bytes", max)
	}
	return b, nil
}

func readAgentHTTPBody(r io.Reader) ([]byte, error) {
	return readBodyLimited(r, MaxAgentHTTPBodyBytes)
}

func readDoHBody(r io.Reader) ([]byte, error) {
	return readBodyLimited(r, MaxDoHRequestBodyBytes)
}