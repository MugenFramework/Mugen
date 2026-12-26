# Reflective Loader Kit (Mugen)

Mugen ships two reflective-loader front-ends plus a **shared inject mapper**:

| Component | Path | Output | Role |
|-----------|------|--------|------|
| **Stage-0 PIC stub** | `payloads/Shellcode/` | `Shellcode.x64.bin` / `.x86.bin` | Prepended to the Demon DLL for **Windows Shellcode** payloads (Artifact Kit `default` / `kayn`). |
| **DLL inject loader** | `payloads/DllLdr/` + `ReflectiveLoaderKit/Common/` | `DllLdr.x64.bin` | Reflective PE map for inject (`MugenReflectiveMap.c`, `MapperUtil.c`); exports `ReflectiveLoader` / `KaynLoader` / `MugenLoader`. |
| **Common mapper** | `ReflectiveLoaderKit/Common/` | (Shellcode + DllLdr) | `MugenMapShellcode`, `MugenReflectiveMap`, `MugenProtectSections`, `MapperUtil`; stage-0 API walk still in `Shellcode/Win32.c`. |

## Rebuild (mingw-w64)

From the repo root (updates `ArtifactKit/` copies):

```sh
./scripts/rebuild-loader-stubs.sh
```

Manual steps:

```sh
cd payloads/Shellcode && make x64 && make x86   # → ../Shellcode.*.bin
cd payloads/DllLdr  && make x64                # → ../DllLdr.x64.bin
cp ../Shellcode.x64.bin ../ArtifactKit/default.x64.bin
cp ../DllLdr.x64.bin ../ArtifactKit/mugen-inject.x64.bin
```

`Shellcode/Scripts/extract.py` parses the PE `.text` section without the `pefile` Python module.
`DllLdr` exports **`KaynLoader`** and **`ReflectiveLoader`** (same mapper).

Reflective DLLs built by the teamserver expose **`ReflectiveLoader`** or **`KaynLoader`** exports; Demon resolves them in `GetReflectiveLoaderOffset()`.

## Beacon Builder

- **ArtifactTemplate** `default` / `kayn` → shellcode stub (`ArtifactKit/default.x64.bin` or legacy `Shellcode.x64.bin`).
- **ArtifactTemplate** `mugen-inject` → `ArtifactKit/mugen-inject.x64.bin` (DllLdr extract) when operators want the inject mapper as the shellcode prefix (advanced; test before deploy).

Long-term goal (roadmap): consolidate stage-0 and inject loaders under a single Mugen-owned implementation; until then both trees are first-class and documented here.