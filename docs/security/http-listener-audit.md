# HTTP/S agent listener audit (v0.3)

Status: **draft** (code review 2026-12-27)  
Scope: **HTTP/HTTPS** (`pkg/handlers/http.go`), **external C2** (`external.go`), **DoH** (`doh.go`), shared **`parseAgentRequest`**.  
Out of scope: operator WebSocket, DNS raw listener codec details, TLS certificate pinning.

---

## Executive summary

| Area | Verdict |
|------|---------|
| Request authentication | **Profile camouflage** (headers, URI, User-Agent) — not cryptographic agent auth |
| Body size limits | **Was missing** on HTTP/external; **added** `MaxAgentHTTPBodyBytes` (16 MiB) and DoH cap (64 KiB) |
| IP attribution | Plain `RemoteAddr` or **trusted** `X-Forwarded-For` when `BehindRedir` — spoofable without proxy config |
| Error surface | Failed parses → **fake nginx 404** (good for blending; limited server-side signal) |
| Agent protocol auth | **Magic value** + Demon AES / Tengu ChaCha20 — see [c2-crypto-audit.md](c2-crypto-audit.md) |

---

## HTTP/HTTPS listener (`http.go`)

### Camouflage gates (before `parseAgentRequest`)

1. **Custom headers** from listener profile — value match is case-insensitive; `Connection` and `Accept-Encoding` skipped.
2. **URI** must match one of `Config.Uris` when configured.
3. **User-Agent** exact match when `Config.UserAgent` set.
4. **Host** header — intentionally **not** validated (redirector flexibility); TODO in source.

Failures log a warning and return `fake404` (nginx HTML + `Server: nginx`). Legitimate misconfiguration can look like scanning noise.

### Request body

Previously: `io.ReadAll` with **no upper bound** (DoS via memory).  
Now: `readAgentHTTPBody` enforces **16 MiB**; oversize → parse failure path (404).

### Response path

Successful agent handling writes raw bytes then `AbortWithStatus(200)`. Profile **response headers** applied before write.

### TLS

Auto-generated RSA certs when profile certs empty; files under Logr listener path (`0644` cert on disk).

---

## External C2 (`external.go`)

Same unbounded read issue as HTTP — now uses `readAgentHTTPBody`. No header/URI/User-Agent camouflage (trust boundary is whoever can reach the external route).

---

## DNS-over-HTTPS (`doh.go`)

Content-Type must include `application/dns-message`. QNAME must suffix-match listener domain. Body now capped at **64 KiB** per request.

---

## Shared parsing (`parseAgentRequest`)

- Dispatches on **magic**: Demon, Tengu, else service agent.
- No rate limiting per IP at handler layer (operator auth backoff is WS-only).
- Parser failures return `Success=false` → HTTP 404.

---

## Recommendations (roadmap)

| Priority | Item |
|----------|------|
| P1 | Per-listener **rate limit** / connection limits on agent ports — **v0.3**: `180` POST/min/IP (HTTP, external, DoH), memory-only |
| P1 | Document **reverse proxy** requirements when `BehindRedir` (first XFF hop trusted) |
| P2 | Optional **Host** header allowlist for redirector chains |
| P2 | Integration test: HTTP POST with valid profile headers + minimal Demon/Tengu frame (`http_camouflage_test.go` covers UA/URI gate + bad body → 404) |
| P3 | Harden file permissions on generated TLS keys (avoid world-readable where OS allows) |

**Implemented in v0.3 (this branch):** HTTP/external/DoH body size caps; per-IP rate limit (`agent_ip_rate_limit.go`); embedded fake nginx 404; this audit note.