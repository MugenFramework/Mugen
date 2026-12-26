# Demon loading pipeline (v0.2)

## Windows Shellcode format

1. **Stage-0** (`payloads/Shellcode/`) - PIC stub, no import table.
2. **Core** - reflective DLL built with `-DSHELLCODE` (PE image mapped by the stub).

Output: `stub || demon.dll` (teamserver `FILETYPE_WINDOWS_RAW_BINARY`).

Rebuild stubs: `./scripts/rebuild-loader-stubs.sh` or `make -C payloads/ReflectiveLoaderKit`.

## Inject / fork .NET

Reflective DLLs (e.g. `DotnetHost.x64.dll`) may export:

| Export | Role |
|--------|------|
| `ReflectiveLoader` | Cobalt-compatible name |
| `KaynLoader` | Legacy Havoc name |
| `MugenLoader` | Mugen alias |

`GetReflectiveLoaderOffset()` in `inject/InjectUtil.c` resolves any of the above. Inject shellcode prefix: **ArtifactTemplate** `mugen-inject` (`DllLdr.x64.bin`).

## Shared mapper (`ReflectiveLoaderKit/Common/`)

| Module | Used by |
|--------|---------|
| `MugenMapShellcode.c` | Stage-0 (`Shellcode/Entry.c`) - headerless map + `KAYN_ARGS` |
| `MugenReflectiveMap.c` | Inject (`DllLdr/Entry.c`) - full PE + IAT/TLS |
| `MugenProtectSections.c` | Both paths |
| `MugenRelocShellcode.c` | Stage-0 reloc bias |
| `MapperUtil.c` | Inject API hash + IAT |

**API resolution:** `MugenApiResolve.c` - `MugenModuleByHash` / `MugenExportByHash` / `MugenHashString` (stage-0 + inject; `MapperUtil` wraps for forwarders/IAT). Legacy `Shellcode/Source/Win32.c` is unused.

## Roadmap

- **Rename** remaining Kayn symbols (`KAYN_ARGS`, etc.) in Demon core.
- **Full PIC agent** - `payloads/Demon/docs/PIC.md`.