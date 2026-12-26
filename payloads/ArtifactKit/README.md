# Artifact Kit (shellcode loader stubs)

Mugen shellcode payloads prepend a **loader stub** to the compiled Demon reflective DLL.

| Template ID | File (x64) | Notes |
|-------------|------------|--------|
| `default` / `kayn` | `default.x64.bin` or `../Shellcode.x64.bin` | Kayn-style reflective DLL mapper (same as legacy Havoc stub). |
| Custom | `{name}.x64.bin` | Drop your stub here; select name in Beacon Builder **ArtifactTemplate**. |

Rebuild stubs from `payloads/Shellcode/` (`make x64`) and copy `../Shellcode.x64.bin` → `ArtifactKit/default.x64.bin` when updating the loader.