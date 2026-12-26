# Demon .NET assembly execution

## Shipped (v0.2)

- Console: `execute-assembly <path> [args]` or `dotnet inline-execute <path> [args]`
- Teamserver resolves bare resource names (`execute-assembly Seatbelt.exe`)
- Implant loads CLR in the **Demon process**, redirects console to a **named pipe**, streams output on later check-ins (`DotnetPush` / `DEMON_OUTPUT`)
- AMSI/ETW HWBP bypass optional (payload config)

## Sacrificial process (`--fork`)

```text
execute-assembly --fork <path> [args]
```

1. Demon creates a **named pipe** (server) and spawns the sacrificial process from injection config.
2. Reflective-injects `payloads/DotnetHost/DotnetHost.x64.dll` + `DllLdr.x64.bin` with a `DOTNET_FORK_PARAMS` buffer.
3. Child runs CLR and writes console output to the pipe; parent streams it on beacon until the child exits.

Build the host DLL: `payloads/DotnetHost/README.md`. Without `DotnetHost.x64.dll` on the teamserver, `--fork` tasks fail at dispatch with a clear error.