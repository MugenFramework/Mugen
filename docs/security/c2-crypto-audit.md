# C2 application-layer cryptography audit (v0.3)

Status: **draft** (code review 2026-12-27, branch `docs/c2-crypto-audit`)  
Scope: **Tengu** (Linux), **Demon** (Windows, AES-CTR legacy + optional ChaCha20), **teamserver** handlers and persistence.  
Out of scope: TLS/JA3, malleable HTTP profile, operator WebSocket KEX (separate roadmap item).

This document answers the Phase **1b** roadmap questions: integrity, authentication, replay, key lifecycle, desync, and a path toward **AEAD**.

---

## Executive summary

| Area | Verdict |
|------|---------|
| Confidentiality (passive sniff) | Partial: ChaCha20/AES-CTR hide payloads **if** session keys stay secret |
| Integrity / authenticity | **Weak**: stream ciphers only (`NewUnauthenticatedCipher`), no MAC/Poly1305 |
| Session key establishment | **Weak**: keys or key material appear **in cleartext** on first registration (Tengu INIT; Demon first 48 bytes) |
| Replay resistance | **Not implemented** at application layer |
| Key separation | Per-agent session keys; Demon reuses AESKey buffer for ChaCha20 key when `CH2` marker set |
| Maturity | Suitable for lab; **audit required** before treating as production-grade C2 crypto |

**Recommendation:** design **ChaCha20-Poly1305** (or encrypt-then-MAC) with an explicit handshake version; keep legacy agents on documented downgrade path until deprecation.

---

## Tengu (Linux agent)

### Wire formats (current)

**Registration (INIT)** - sent **without** ChaCha20 wrapper (`g_chacha_ready == 0` until after INIT response).

- Body includes **32-byte raw ChaCha20 session key** at end of INIT (`ParseTenguRegisterRequest`, `main.c`).
- Anyone who sees INIT learns the full session key for that agent.

**After INIT** (`encrypted_c2_post` in `payloads/Tengu/src/main.c`):

| Direction | Format |
|-----------|--------|
| Agent → teamserver | `[header:12 BE][nonce:12][chacha20_ciphertext(body)]` |
| Teamserver → agent | `[nonce:12][chacha20_ciphertext(payload)]` |

- Nonces: `tengu_getrandom` / `crypto/rand` (12 bytes per message), **not monotonic**; no replay cache.
- Cipher: RFC 8439 ChaCha20, counter **0** (`chacha20_xcrypt`, `TenguEncrypt` / `TenguDecrypt`).

### Teamserver path

- `teamserver/pkg/handlers/tengu_handler.go`: decrypt if `len(ChaCha20Key)==32`, else parse body as plaintext.
- Keys stored **base64 in SQLite** (`TS_Agents.ChaCha20Key`).
- Decrypt failure: log + reject check-in (`return Response, false`); does not process garbage as plaintext when key exists.

### Findings (Tengu)

| ID | Severity | Finding |
|----|----------|---------|
| T1 | **High** | INIT sends session key in **cleartext**; confidentiality depends entirely on transport (TLS/profile), not app crypto |
| T2 | **High** | No message authentication: ChaCha20 stream only; bit-flipping and truncation are not cryptographically detected |
| T3 | **Medium** | No replay window: duplicate ciphertext replays accepted if observer replays at HTTP layer |
| T4 | **Medium** | Nonce random 96-bit: collision unlikely, but no explicit uniqueness check per session |
| T5 | **Low** | If DB has no key but agent sends encrypted frames, handler may parse ciphertext as commands (`ChaCha20Key` missing path) |
| T6 | **Info** | Session key is generated **at implant runtime** (`tengu_getrandom`), not baked into build artifact (differs from “build-time key” concern for Tengu; still exposed on INIT) |

---

## Demon (Windows agent)

### Wire formats (current)

Registration (`ParseDemonRegisterRequest` / `demons.go`):

1. First **32 + 16 bytes** read as `AESKey` and `AESIv` **in cleartext**.
2. If key non-empty, remainder of buffer decrypted with `DemonSessionXCrypt` (AES-CTR legacy or ChaCha20 when IV marker `0xFF,"CH2"`).

Job payloads (`BuildPayloadMessage`):

- Per-job fields encrypted with `DemonSessionXCrypt` on the data blob only (key/IV from session).

ChaCha20 Demon builds (`teamserver/pkg/common/crypt/chacha20.go`):

- Same pattern as Tengu: **unauthenticated** ChaCha20, nonce from IV first 12 bytes, `CH2` marker in bytes 12–15.

### Findings (Demon)

| ID | Severity | Finding |
|----|----------|---------|
| D1 | **High** | Session key (+ IV) sent in **cleartext prefix** on registration; same class as T1 |
| D2 | **High** | AES-CTR and ChaCha20 paths lack authentication (CTR malleability; ChaCha20 stream malleability) |
| D3 | **Medium** | No application-layer replay protection on demon frames |
| D4 | **Medium** | Legacy AES-CTR remains for older agents; dual code path increases audit surface |
| D5 | **Info** | ChaCha20 key duplicated into `ChaCha20Key` DB column when `DemonUsesChaCha20(iv)` |

---

## Cross-cutting topics

### Integrity

Neither agent uses AEAD. Forging or modifying ciphertext bytes affects decrypted plaintext in predictable ways (stream cipher XOR). **Mitigation:** ChaCha20-Poly1305 per frame or HMAC over `(nonce || ciphertext || session_id || direction)`.

### Authentication (agent ↔ teamserver)

- **Agent identity** today: `AgentID` in header + magic value; **not** bound cryptographically to session key after INIT.
- **Server identity** to agent: not cryptographically bound beyond TLS; jobs are not signed.
- **Mitigation:** mutual auth via KDF(handshake_secret, labels) or signing key established in authenticated handshake.

### Replay

No sequence numbers, timestamps, or nonce stores on teamserver for Tengu/Demon application frames. Replaying a valid HTTP request may re-execute or confuse task state depending on command idempotency (roadmap: task idempotency).

### Key lifecycle

| Event | Tengu | Demon |
|-------|-------|-------|
| Generate | Implant runtime, `getrandom` | Implant registration packet |
| Deliver to TS | INIT cleartext | First 48B cleartext |
| Store | SQLite base64 | SQLite AESKey/AESIv (+ ChaCha20Key) |
| Restore | v0.2+ ChaCha20Key column | AES + optional ChaCha20 |
| Rotate | None | None |
| Compromise impact | Full session decrypt + forge until agent re-registers | Same |

**Build-time extraction:** Tengu **profile/config** may contain listener URLs/secrets; **session key itself is runtime**. Demon binary may embed listener config; session keys still from live registration unless operator reuses static material in custom builds.

### Desynchronization

- Tengu: decrypt failure → failed check-in; agent may retry with new nonces; no explicit resync protocol.
- Demon: `AgentID != DemonID` after decrypt → failed init.
- Teamserver restart: requires persisted keys (v0.2 fixed Tengu missing-key zombie sessions).

---

## Target design

Status: **Tengu AEAD v2** on teamserver + implant. **Demon AEAD v2** on teamserver only ([`demon-aead-v2-wire.md`](demon-aead-v2-wire.md)). **INIT** registration remains cleartext for both agents.

### v0.3.1 MVP (smallest useful step)

1. **Document** legacy wire formats (this file) and version byte.
2. **INIT v2 handshake** (optional profile flag):
   - ECDH or ephemeral key encapsulated in TLS-only channel is insufficient alone; prefer **encrypted INIT** under teamserver listener static DH or pre-shared profile key, or **X25519 + ChaCha20-Poly1305** first flight.
3. **Frame format v2:** `[version:1][nonce:12][ciphertext][tag:16]` ChaCha20-Poly1305.
4. **Replay:** 64-bit sequence per direction in AAD; reject non-increasing except resync window.

### Compatibility matrix (planned)

| Agent | Profile flag | Wire | Teamserver |
|-------|--------------|------|------------|
| Tengu legacy | `app_crypto=chacha20_stream` | current | supported |
| Tengu v2 | `app_crypto=chacha20_aead_v2` | AEAD + seq | **teamserver** `TenguDecryptInbound` / `TenguEncryptOutbound` |
| Demon legacy | AES-CTR | current | supported |
| Demon CH2 stream | `DEMON_USE_CHACHA20` | current | supported |
| Demon AEAD | TBD compile flag | AEAD + seq | **teamserver** `DemonDecryptInbound` / `DemonWriteJobResponse` |

### Tests to add

- Round-trip AEAD unit tests (Go + implant test vectors).
- Negative tests: tampered tag, replayed seq, wrong key — **Tengu + Demon** (`tengu_aead_v2_test.go`, `demon_aead_v2_test.go`).
- Fuzz `ParseHeader` (`parse_header_fuzz_test.go`, `go test -fuzz=FuzzParseHeader`).
- INIT handshake vectors in `teamserver/pkg/agent/*_test.go`.
- Fuzz `TenguDecrypt` / `ParseHeader` with random buffers (no panic).

---

## Code references

| Component | Path |
|-----------|------|
| Tengu encrypting transport | `payloads/Tengu/src/main.c` (`encrypted_c2_post`, INIT) |
| Tengu ChaCha20 | `payloads/Tengu/src/chacha20.c` |
| Tengu register + crypto | `teamserver/pkg/agent/tengu.go` |
| Tengu HTTP handler | `teamserver/pkg/handlers/tengu_handler.go` |
| Demon session crypto | `teamserver/pkg/common/crypt/chacha20.go`, `BuildPayloadMessage` |
| Demon register | `teamserver/pkg/agent/demons.go`, `agent.go` |
| DB persistence | `teamserver/pkg/db/agents.go` |

---

## Roadmap mapping

| ROADMAP Phase 1b item | This document |
|----------------------|---------------|
| Audit report | Sections above + findings tables |
| Build-time key risk | Key lifecycle + T6/D1 |
| Target design AEAD | Target design section |
| Implement MVP hardening | Teamserver AEAD v2 merged; payload + INIT encryption open |

---

## Next engineering branches (suggested)

1. `feat/tengu-aead-v2` - implant + handler + flag in profile (do not remove stream mode).
2. `feat/demon-aead` - align with Demon `CH2` evolution.
3. `test/c2-crypto-vectors` - shared test vectors JSON.

Reviewers: treat **T1/T2/D1/D2** as architecture priorities before new operator UX or Havoc rewrite.