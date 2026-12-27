# Demon application crypto v2 (AEAD) — teamserver

Teamserver: `pkg/agent/demon_aead_v2.go` (same frame as Tengu v2: `0x02`, ChaCha20-Poly1305, 8-byte seq).

## Status

- **Teamserver**: inbound `0x02` on existing Demon sessions (32-byte `AESKey`) upgrades to AEAD; responses use plain job packages sealed in one AEAD frame.
- **Implant**: not implemented in this release — legacy AES-CTR / ChaCha20 stream only.

## Frame

Identical to [`payloads/Tengu/docs/AEAD-v2-wire.md`](../../payloads/Tengu/docs/AEAD-v2-wire.md) inner layout after the 12-byte Demon header (`Size`, `Magic`, `AgentID`).

## INIT / register

Unchanged — registration and Demon `DEMON_INIT` reconnect stay on legacy crypto.