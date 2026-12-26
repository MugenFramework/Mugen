# DotnetHost (sacrificial execute-assembly)

Reflective DLL injected by Demon when the operator runs:

```text
execute-assembly --fork C:\path\Seatbelt.exe [args]
```

The parent implant keeps the **named pipe server**; this DLL runs CLR inside the configured sacrificial process (`Spawn64` / `Spawn86`).

## Build

On Linux with mingw-w64:

```sh
cd payloads/DotnetHost
make CC=x86_64-w64-mingw32-gcc
```

Install the artifact as `DotnetHost.x64.dll` in this directory (the teamserver reads that path).

Requires Demon headers (`../Demon`). The Makefile links a trimmed Demon core (`Dotnet.c`, `Runtime.c`, `MiniStd.c`) plus `HostLdr.c` / `HostStubs.c` (no full `Win32.c`).

After `make`, `teamserver` tests in `dotnet_host_test.go` and `execute-assembly --fork` expect `DotnetHost.x64.dll` in this directory.

## Protocol

Parameter block layout: `payloads/Demon/include/core/DotnetFork.h` (`DOTNET_FORK_PARAMS` + assembly bytes + UTF-16 args).