# Demon application crypto v2 (AEAD) — teamserver

Teamserver: `pkg/agent/demon_aead_v2.go` (same frame as Tengu v2: `0x02`, ChaCha20-Poly1305, 8-byte seq).

## Status

- **Teamserver**: inbound `0x02` on existing Demon sessions (32-byte session key) upgrades to AEAD; responses use plain job packages sealed in one AEAD frame.
- **Implant**: `payloads/Demon/src/crypt/DemonAeadV2.c` (Monocypher). Build flag **`DemonAeadV2=true`** → `-DDEMON_AEAD_V2=1`. INIT / metadata registration stays legacy stream crypto.

## Frame

Identical to [`payloads/Tengu/docs/AEAD-v2-wire.md`](../../payloads/Tengu/docs/AEAD-v2-wire.md) inner layout. On HTTP, bytes after the 12-byte header (`Size`, `Magic`, `AgentID` BE) are either legacy stream ciphertext (from byte 20 in the full package) or a single `0x02` AEAD frame whose plaintext is `CommandID || RequestID || …` (everything that followed the header before sealing).

## INIT / register

Unchanged — registration and Demon `DEMON_INIT` reconnect stay on legacy crypto.