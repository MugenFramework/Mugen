# PIC agent engineering (roadmap)

## Current (v0.2)

| Component | PIC | Mechanism |
|-----------|-----|-----------|
| Stage-0 stub | Yes | `-nostdlib`, hashed APIs, custom linker script |
| Demon core | No (reflective PE) | IAT filled when stub maps the DLL |

Verified on Linux: `./scripts/verify-shellcode-artifact.sh` (stubs are raw, not `MZ`). Hash parity with Demon: `go test ./pkg/common/builder/ -run Loader`.

Operators: **Windows Shellcode** + `default` ArtifactTemplate.

## Target

One **flat PIC blob** (no PE headers at rest) for third-party loaders/crypters.

### Required work

1. **Output format** — **partial (v0.2):** combined `stub||PE` validated at build time; sidecars `*.stub.bin`, `*.core.pe`, `*.layout.txt`; `scripts/split-shellcode-bin.sh` (`shellcode_layout.go`).
2. **Imports** — resolve every external at build time or via hashed bootstrap (no `.idata`).
3. **Relocations** — RIP-relative data; no reliance on `ImageBase` from PE optional header.
4. **Entry** — single offset known to loaders; drop `DllMain` PE contract.
5. **Tests** — round-trip execute in VM lab; compare behaviour with `stub||dll`.

**v0.2 (shipped):** combined shellcode buffer, PIC stub, layout/split tooling — operators encrypt/inject the **whole** `.bin` (entry offset `0`).

**v0.3:** flat agent without PE core (`ROADMAP.md` → Demon flat PIC agent).