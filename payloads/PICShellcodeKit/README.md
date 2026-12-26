# PIC Shellcode Kit (Demon)

## What is PIC today

| Layer | PIC? | Notes |
|-------|------|--------|
| **Loader stub** (`payloads/Shellcode/`) | Yes | Built with `Scripts/Linker.ld`, `-nostdlib`, hashed API resolution - no import table in the stub. |
| **Demon core** (reflective DLL) | Partial | Built with `-DSHELLCODE`; still a PE image mapped by the stub (IAT resolved at map time). |

Full shellcode output = **`stub || demon.dll`** (see teamserver shellcode build and Artifact Kit).

## Roadmap target

A **single PIC blob** for the entire agent (no PE import table, RIP-relative) for arbitrary external loaders/crypters. That requires a new Demon output format (not just the stage-0 stub). Track as v0.2+ / v0.3 engineering.

## Operator workflow (current)

1. Build payload format **Windows Shellcode** in the client.
2. Pick **ArtifactTemplate** (`default` recommended).
3. Optional: `./scripts/rebuild-loader-stubs.sh` after stub changes (mingw on Linux).
4. Crystal Palace operators: export `.core.dll` and link externally (`CrystalPalaceKit/README.md`).

## Verifying stub size

The teamserver logs `shellcode layout: stub=N core=M` when building. Sidecars (`<payload>.stub.bin`, `<payload>.core.pe`, `<payload>.layout.txt`) are written next to the output file.

Manual split: `./scripts/split-shellcode-bin.sh <combined.bin> <stub_bytes> <prefix>`