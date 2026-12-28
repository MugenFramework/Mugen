# Core operator commands (v1)

Operators should learn one **baseline** vocabulary, then agent-specific **platform** tools, then **Modules** for depth. Implants stay small; SA/AD/lateral richness lives in `MugenFramework/Modules` (`demon/`, `tengu/`).

Source of truth for client help bucketing: `client/src/Util/CoreOperatorCommands.cc`.

## Layers

| Layer | Role |
|-------|------|
| **Core** | Session control, exec, identity, files, processes, tasks. Same *ideas* on Demon and Tengu; names differ where OS differs (`dir` vs `ls`). |
| **Networking** | Pivot, SOCKS, port forward when `networking` capability is present. |
| **Platform** | OS-specific (Windows token/net/CLR/inject; Linux PTY/persist/memfd/ssh-jump). |
| **Modules** | Python + BOF packs under `demon/` and `tengu/` (SA, remote ops, etc.). |

## Shared core (both agents today)

Commands that exist on **both** with the same name (or documented alias):

`sleep`, `checkin`, `exit`, `shell`, `whoami`, `ps`, `pwd`, `cd`, `cat`, `download`, `upload`, `mkdir`, `cp`, `task`

### Name aliases (same tier, different spelling)

| Idea | Demon | Tengu |
|------|--------|--------|
| List dir | `dir` | `ls` |
| Remove | `remove` | `rm` |
| Kill PID | `proc kill` | `kill` |
| Copy/move | `cp`, `mv` | `cp` (no `mv` in core list yet) |

### Demon-only core (v1)

`job`, `proc` (module), `remove`, `mv`, `dir`

`checkin` exists on **both** agents: operator-forced metadata refresh (Tengu sends session fields; Demon sends full DemonMetaData).

## Networking (both, capability-gated)

| Demon | Tengu |
|--------|--------|
| `pivot`, `rportfwd`, `socks` | `pivot tcp`, `rportfwd`, `socks5` |

## Platform (do not require on the other OS)

**Demon (Windows)** — non-exhaustive: `token`, `powershell`, `inline-execute`, `shellcode`, `dll`, `execute-assembly`, `dotnet`, `net`, `config`, `screenshot`, `transfer`, `luid`, `klist`, `purge`, `ptt`, …

**Tengu (Linux)** — in implant today: `pty`, `id`, `env`, `chmod`, `bof` / `inline-execute`, `memfd`, `persist`, `screenshot`, `ssh-jump`, …

## Move to Modules (policy, incremental)

Keep working in implant until a module pack owns them; **do not add new SA features to implant** when a BOF in `tengu/situational-awareness` or `demon/situational-awareness` suffices.

| Tengu (candidates) | Demon (candidates) |
|--------------------|-------------------|
| ~~`arp`, `netstat`, `route`, `ifconfig`, `portscan`, `privesc`, `harvest`~~ (moved to **TenguSA** BOFs v0.3.1) | `net *`, many SA BOFs (`whoami-all`, … in SA pack) |
| `keylog`, `procdump` (implant today; module migration later) | Extended identity: `whoami-all` (SA BOF) vs core `whoami` |

## Modules layout

See `MugenFramework/Modules` README: `demon/situational-awareness/`, `tengu/situational-awareness/`.

Client auto-load: `MUGEN_MODULES` or `~/.mugen/modules` (+ `demon/*/*.py`, `tengu/*/*.py`).

## Identity

- **Tengu** `whoami`: built-in, teamserver session sync on euid change.
- **Demon** `whoami`: built-in lean (user, elevation, integrity).
- **Demon** `whoami-all`: SA module BOF (full `/all`-style), not core.