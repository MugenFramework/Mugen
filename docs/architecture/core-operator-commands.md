# Core operator commands (v1, design)

Operator-facing vocabulary shared across Demon and Tengu. **Implementations differ by OS**; names and `help` should align where there is real overlap. Everything outside this list belongs in **MugenFramework/Modules**, not in the implant as open-ended growth.

Related: [agent-capabilities.md](agent-capabilities.md).

## Goals

- Same cheat sheet for the **overlap** (sleep, check-in, exec, files, processes, identity).
- **Slightly fatter core** on both agents: identity and SA basics are first-class, not “missing until you load a script”.
- **Modules** for depth (whoami `/all`-style richness on Windows, AD, lateral movement, Linux-only tricks).
- Capabilities and client gating decide **UI**, not agent magic strings.

## Core command set (v1 target)

| Command family | Purpose | Demon (Windows) | Tengu (Linux) |
|----------------|---------|-----------------|---------------|
| `sleep` | beacon timing | built-in | built-in |
| `checkin` | force callback | built-in | built-in |
| `exit` | end session / thread / process | built-in (+ caps) | built-in |
| `shell` / exec | run command | `shell`, `powershell`, … | `shell`, `exec`, PTY |
| `fs` | list, read, write, minimal ops | built-in | built-in |
| `proc` / `ps` | process list, minimal kill | built-in | built-in |
| `whoami` | identity for operator + session table | **core v1** (lean); extended via module | built-in (teamserver session sync on euid change) |
| `job` / `task` | background work | built-in | built-in |
| `pivot` / networking | when capability `networking` | built-in | built-in (where shipped) |

Platform-only commands (`token`, `registry`, `persist` variants, etc.) stay on the relevant agent; they are **not** required on the other.

### Identity (`whoami`)

- **Tengu**: keep native `whoami` (/ `whoami all`) and teamserver coupling for live privilege display.
- **Demon v1**: add a **lean** built-in `whoami` (user, groups summary, integrity) so operators are not blocked when no module is loaded.
- **Modules**: optional **extended** SA (e.g. Windows BOF `whoami /all` without `cmd.exe`) under `demon/situational-awareness/`, not a second conflicting top-level name.

## What stays in Modules

- Broad situational awareness BOFs (ARP, netstat, WMI, …) on Windows.
- Linux-only recon (namespace detect, ssh inventory, spray, persist **helpers**, escape vectors) on Tengu.
- Lateral movement, credentials, kerberos, etc.

One Python entry point per pack; operators type command names, not `bof foo.o`.

## Modules repository layout (target)

Split by agent, avoid agent-branded top-level folder names (e.g. retire `TenguSA/` as a public layout).

```text
MugenFramework/Modules/
  demon/
    situational-awareness/    # today: SituationalAwareness/
    remote-ops/
    …
  tengu/
    situational-awareness/    # today: TenguSA/
    …
  shared/
    Template/                 # module authoring template
```

Migration: move trees with compatibility symlinks or a short deprecation window in README; client `RegisterCommand` paths must still resolve `ObjectFiles/` next to each `.py`.

Auto-load (client v1): flat `*.py` under `MUGEN_MODULES` or `~/.mugen/modules/`, plus one `*.py` per pack in `demon/<pack>/` and `tengu/<pack>/`. Example: `export MUGEN_MODULES=~/github/Mugen/Modules`.

## Client / help UX (follow-up)

- `help`: section **Core** (shared names) + **Modules** (loaded Python).
- Autocomplete: core first; module commands when script loaded and `bof` capability present.

## Out of scope for v1

- Identical output format between Demon and Tengu for every command.
- Moving Tengu session-sync identity logic into a module without a teamserver design pass.
- Renaming every legacy Havoc module in one shot (incremental moves under `demon/` / `tengu/`).