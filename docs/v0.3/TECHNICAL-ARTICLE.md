# Mugen v0.3 (*The Girl Downstairs*) — technical article

**Status:** living document (draft, expanded over the v0.3 cycle)  
**Branch:** `develop/v0.3/the-girl-downstairs`  
**Last updated:** 2026-12-28  
**Audience:** operators, contributors, future-you when memory fades

This article is the **narrative + technical spine** for v0.3. The [ROADMAP](../../ROADMAP.md) stays the task list; this file explains *why*, *what shipped*, *how it fits*, and *what is still open*. Extend it when you merge features — do not rely on chat history.

---

## 1. North star

v0.3 is not a feature dump. The guiding line from the roadmap:

> **Operational trust** — inherited Havoc-shaped architecture is acceptable only if it is **reliable and defensible**. Large rewrites and greenfield agents wait behind foundations (review, tests, crypto honesty, migrations).

Practically, v0.3 delivers:

1. **Stable operations** — multi-operator teamserver, task durability, DB migrations, WS hardening, E2E smoke in CI.
2. **Honest C2 crypto** — published audit, AEAD v2 path (Tengu/Demon), INIT hardening options; no pretense that stream ChaCha20 alone is “production AEAD”.
3. **Multi-agent architecture (start)** — capabilities on the wire, UI gating, shared operator vocabulary, Modules layout — without assuming every future agent is Demon or Tengu.

**Explicitly out of v0.3.0:** macOS agent; removing Python; replacing Havoc in one shot.

**Tag `v0.3.0` when (gate):** no known P0 client crash paths; operator auth hardened; published C2 audit + plan; E2E demo script with check-in; reproducible Windows lab; DB/profile migration documented; `MugenFramework/Modules` still works. Everything else can ship in **v0.3.x**.

---

## 2. Release map (phases)

```mermaid
flowchart LR
  P1[Phase 1 Core stability]
  P1b[Phase 1b C2 crypto]
  P2[Phase 2 Architecture]
  P3[Phase 3 Operator UX]
  P4[Phase 4 Extensibility]
  P5[Phase 5 Ecosystem]
  P1 --> P1b
  P1b --> P2
  P2 --> P3
  P2 --> P4
  P3 --> P5
  P4 --> P5
```

| Phase | Theme | v0.3 focus |
|-------|--------|------------|
| 1 | Core stability | Client/operator WS, auth, persistence, E2E, SQLite migrations |
| 1b | C2 crypto audit | Integrity, replay, keys; AEAD v2 MVP |
| 2 | Architecture | Capabilities, core commands, Modules partition, task model (start) |
| 3 | Operator UX | Attribution, timeline, workspace (stretch → v0.3.1+ / v0.4) |
| 4 | Extensibility | Language-agnostic extension API; Go SDK reference |
| 5 | Ecosystem | Compose lab, contributor docs, multi-teamserver client (v0.4+) |

---

## 3. System context (what v0.3 touches)

```text
                    ┌─────────────────┐
                    │  Qt Mugen client │
                    │  WS + Packager   │
                    │  Capabilities    │
                    └────────┬────────┘
                             │ operator TLS + optional KEX (ChaCha20-Poly1305 envelopes)
                             ▼
                    ┌─────────────────┐
                    │   Teamserver     │
                    │   SQLite (v1+)   │
                    │   JobWire replay  │
                    └────────┬────────┘
           HTTP/S/DNS/DoH/TCP │ agent listeners (rate limit, body caps, fake 404)
                             ▼
              ┌──────────────┴──────────────┐
              ▼                             ▼
       ┌─────────────┐               ┌─────────────┐
       │ Demon (Win)  │               │ Tengu (Lin) │
       │ AES/ChaCha20 │               │ ChaCha20/AEAD│
       │ + Modules    │               │ + Modules    │
       └─────────────┘               └─────────────┘
              │                             │
              └───────────┬─────────────────┘
                          ▼
              MugenFramework/Modules
              demon/*  tengu/*  shared/template
```

**Trust domains (important for Phase 4):**

- **Operator client** — Python embedded; loads `MUGEN_MODULES`; not the same trust boundary as teamserver.
- **Teamserver** — authoritative sessions, tasks, keys in DB, listener surface.
- **Implant** — minimal core; SA/AD depth in Modules BOFs.

---

## 4. Phase 1 — core stability (largely shipped)

### 4.1 Operator WebSocket (client + teamserver)

**Problem:** stale connections, dispatch races, and panics on bad packages caused “ghost” UI state and crashes.

**Shipped:**

- Client: WS ping ~45s, Packager ready before dispatch, decode lifecycle guards, exception boundaries on receive (PRs #62, #65).
- Teamserver: read deadlines, ping handling, invalid package handling, dispatch panic barrier (`ws_operator.go`, tests).

**Docs:** [operator-reconnect.md](../operations/operator-reconnect.md), [concurrent-operators.md](../operations/concurrent-operators.md).

### 4.2 Operator authentication and HTTP surface

**Shipped:**

- Per-IP login backoff (memory-only, decay).
- `PasswordKDF` (Argon2id over SHA3 login hash); legacy plaintext password still accepted; CLI `mugen operator hash-password`.
- Optional per-session operator KEX: X25519 + HKDF at login, ChaCha20-Poly1305 on WS envelopes when profile requires it ([operator-ws-kex.md](../security/operator-ws-kex.md)).
- Agent HTTP listener audit: body size caps, 180 POST/min/IP rate limit, embedded fake nginx 404 ([http-listener-audit.md](../security/http-listener-audit.md)).
- Reverse proxy notes: XFF / `BehindRedir` ([reverse-proxy-agent.md](../operations/reverse-proxy-agent.md)).

### 4.3 Task durability and multi-operator concurrency

**Problem:** teamserver restart or race between two operators could **lose** queued work.

**Model (v0.3):**

| State | Storage | Survives TS restart? |
|-------|---------|----------------------|
| Pending jobs not yet delivered | `Agent.JobQueue` + `TS_TaskHistory.JobWire` (schema **v2**) | Yes if persisted as `queued` |
| Replay after restart | `JobWire` re-queue `queued`, rewind stuck `sent` | Yes |

**Also:** mutex on per-agent job queues; dead agent policy clears queue and fails open tasks ([task-durability.md](../operations/task-durability.md), [dead-agent-policy.md](../operations/dead-agent-policy.md)).

### 4.4 SQLite migrations

- `TS_Meta.schema_version`, migrate legacy DB → **v1** with automatic `*.pre-migrate-*.bak`.
- **v0.2 → v0.3 gaps:** teamserver-side notes/tags on `TS_Agents`; `ChaCha20Key` column — required for Tengu jobs after restart ([UPGRADE-v0.3.md](../UPGRADE-v0.3.md), [db-migrate.md](../operations/db-migrate.md)).

### 4.5 Quality gates

- CI: `scripts/e2e-smoke.sh` (teamserver tests, WS tasks, Tengu AEAD golden C).
- `make e2e-demo` wraps smoke; full binary lab documented in script (not CI).
- Client: MinGW Qt cross-compile workflow (`client-build.yml`).

---

## 5. Phase 1b — C2 cryptography (audit + hardening)

### 5.1 Audit verdict (summary)

Full report: [c2-crypto-audit.md](../security/c2-crypto-audit.md).

| Property | Pre-AEAD v0.3 baseline |
|----------|-------------------------|
| Confidentiality (passive) | Partial — stream ciphers if keys stay secret |
| Integrity / authenticity | **Weak** — unauthenticated ChaCha20 / AES-CTR |
| Key establishment | **Weak** — INIT / registration exposes key material in cleartext without transport |
| Replay | **Not** enforced at app layer |

**Design target:** ChaCha20-Poly1305 **v2 frame** with versioned handshake; legacy downgrade documented.

### 5.2 MVP hardening shipped on branch

- **AEAD v2** wire for Tengu and Demon ([demon-aead-v2-wire.md](../security/demon-aead-v2-wire.md), `payloads/Tengu/docs/AEAD-v2-wire.md`).
- **INIT PSK** shared path for encryptable registration when configured; legacy cleartext when PSK absent.
- Golden vectors: `teamserver/pkg/agent/testdata/tengu_aead_v2_golden.json`, `scripts/verify-tengu-aead.sh`.

**Operator implication:** treat v0.3 crypto as **lab-grade unless AEAD + PSK + TLS profile** are configured together; read the audit before any real engagement.

---

## 6. Phase 2 — architecture (in progress)

Phase 2 answers: *How do we add agents and Modules without forking the UI and teamserver every time?*

### 6.1 Agent capabilities (wire v1) — shipped

**Fields** on new session packages (`Session` / `NewSession` `Info`):

| Field | Example | Role |
|-------|---------|------|
| `AgentKind` | `demon`, `tengu`, `external` | Labels, explorer layout |
| `Capabilities` | `console,process_list,file_browser,networking,bof` | Comma-separated tokens |
| `ProtocolVersion` | `1` | Semantics version for this block |

`MagicValue` remains for protocol dispatch and **legacy** clients.

**Derivation today:** teamserver maps magic → default capability set (`teamserver/pkg/agent/capabilities.go`). Future agents can send explicit `Capabilities` without new Qt magic constants.

**Client:** `Util::ApplySessionCapabilities`, `SessionHasCapability`, context menu gating (`AgentCapabilities.hpp` / `.cc`).

**Detail:** [agent-capabilities.md](../architecture/agent-capabilities.md).

**Open:** use `ProtocolVersion` for strict compatibility checks (roadmap TODO).

### 6.2 Core operator commands (v1) — shipped

**Layers:** Core → Networking (capability-gated) → Platform (per OS) → Modules.

Shared core names (both agents):  
`sleep`, `exit`, `shell`, `whoami`, `ps`, `pwd`, `cd`, `cat`, `download`, `upload`, `mkdir`, `cp`, `task`.

**Demon:** built-in lean `whoami` (user, elevation, integrity).  
**Tengu:** built-in `whoami` with session table sync on euid change.  
**Modules:** Demon `whoami-all` / extended SA — not core.

**Client help:** `CoreOperatorCommands.cc` drives Demon/Tengu `help` sections; Python modules listed from `RegisteredCommands`.

**Detail:** [core-operator-commands.md](../architecture/core-operator-commands.md).

### 6.3 Tengu implant slim-down + Modules — shipped (v0.3.1 slice)

**Policy:** extended Linux SA lives in **Modules**, not in `tengu.h`. Fork-and-run via `bof` / `inline-execute` keeps the beacon loop alive.

**Moved from implant + teamserver built-ins to `tengu/situational-awareness` BOFs:**

`netstat`, `arp`, `route`, `ifconfig`, `harvest`, `privesc`, `portscan`.

Teamserver returns a clear error if Modules are not loaded and an operator hits legacy routing; with TenguSA loaded, commands register via `RegisterTenguCommand` and dispatch through Python before the built-in allowlist.

**Still in implant (platform, migration later):** `screenshot`, `keylog`, `procdump`.

**Modules repo layout (canonical):**

```text
Modules/
  demon/          # Windows packs (SA, nanodump, nanorobeus, …)
  tengu/
    situational-awareness/   # ELF BOFs + TenguSA.py
  shared/template/
```

Auto-load: `MUGEN_MODULES` or `~/.mugen/modules` → `demon/<pack>/*.py`, `tengu/<pack>/*.py` (`MugenUi.cc`).

### 6.4 Task / execution / event model — not shipped

Roadmap items still open:

- Separate **task** (operator request) vs **execution** (agent run) vs **event** (telemetry).
- Idempotent completion on reconnect duplicates.
- Operator attribution per task.
- Server-authoritative timestamps.
- Retention when agent row is removed.

### 6.5 External agents — not shipped

Planned: documented wire + reference skeleton (e.g. Talon/Karasu). `AgentKind=external` already exists in capability UX; full SDK is Phase 2 TODO.

---

## 7. Phase 3–5 — preview (not v0.3.0 blockers)

### Phase 3 — operator experience

Presence in shared consoles, global/per-agent **timeline**, engagement/workspace model, sidebar (Sessions / Ops / Resources / Scripts), smarter graph (confirmed vs observed links).

### Phase 4 — extensibility

Mugen Core API contract (language-agnostic), Go reference SDK on teamserver, Python retained, extension manifests, separate operator plugins vs agent extensions.

**Delivery / implants after crypto:** flat PIC Demon ([PIC.md](../../payloads/Demon/docs/PIC.md)), cross-platform HTTP stager generalization.

### Phase 5 — ecosystem

Docker Compose lab, reproducible release builds, architecture + security disclosure, multi-teamserver Qt client, optional gRPC automation transport.

---

## 8. Demon-specific v0.3 context (carried from v0.2)

These underpin v0.3 Windows work but are not “new” in Phase 2:

| Area | State |
|------|--------|
| Reflective loader kit | `ReflectiveLoaderKit/`, hash tests, optional VM scripts |
| PIC shellcode | Stage-0 + reflective core; import directory may remain until flat PIC |
| Crystal Palace compat | Optional operator loader integration |
| .NET fork host | `DotnetHost`, `execute-assembly --fork` |
| Token vault | Labels, integrity columns, spawn via vault |

---

## 9. Operator checklist (v0.3 stack)

1. **Teamserver** on `develop/v0.3/the-girl-downstairs` (or release tag when cut).
2. **Migrate DB** — backup created automatically; verify `schema_version`.
3. **Tengu sessions** — one check-in after TS upgrade so `ChaCha20Key` repopulates.
4. **Client** ≥ 0.3.0 — optional `MinClientVersion`, TLS pin, session KEX per profile.
5. **Modules** — clone `MugenFramework/Modules` `main`, set `MUGEN_MODULES` to repo root.
6. **Profiles** — review listener audit settings (rate limit, body max).
7. **Crypto** — read [c2-crypto-audit.md](../security/c2-crypto-audit.md); enable AEAD v2 + INIT PSK when testing hardened paths.

---

## 10. Open items tracker (sync with ROADMAP)

Use this as a quick “article view” of unchecked roadmap work. Update when closing items.

**Phase 2 (architecture):**

- [ ] `ProtocolVersion` compatibility enforcement
- [ ] External agent SDK MVP (wire doc + skeleton)
- [ ] Demon protocol document (stable framing for maintainers)
- [ ] Task vs execution vs event model + idempotency + attribution + retention

**Phase 3–5:** see [ROADMAP](../../ROADMAP.md) § Phase 3–5.

**Ongoing:** C2 crypto findings until closed; concurrency tests at scale; `.yaotl` version notes each release.

---

## 11. Key source anchors (for contributors)

| Topic | Location |
|-------|----------|
| Capabilities derivation | `teamserver/pkg/agent/capabilities.go` |
| Session package fields | `teamserver/pkg/events/demons.go`, `Packager.cc` |
| Client capability gating | `client/src/Util/AgentCapabilities.cc`, session widgets |
| Core command help | `client/src/Util/CoreOperatorCommands.cc` |
| Module auto-load | `client/src/UserInterface/MugenUi.cc` |
| Tengu command routing | `teamserver/pkg/agent/tengu.go` |
| DB schema | `teamserver/pkg/db/schema.go` |
| Operator WS | `teamserver/pkg/handlers/ws_operator.go` |

---

## Changelog (article)

| Date | Author / note | Change |
|------|----------------|--------|
| 2026-12-28 | Initial article | Phases 1–1b summarized from shipped docs; Phase 2 capabilities, core commands, Tengu→Modules offload, Modules `demon/`/`tengu/` layout; open items list. Merged Mugen PR #71 into `develop/v0.3/the-girl-downstairs`. |

---

*Next edits:* add Phase 2 task-model design when implemented; expand external agent section when wire MVP lands; cut a “v0.3.0 release notes” excerpt from §4–6 when tagging.