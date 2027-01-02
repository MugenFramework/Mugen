# Mugen Roadmap

This document tracks planned features, improvements, and long-term goals for the Mugen framework. Items are grouped by component and roughly ordered by priority within each section. Nothing here is a commitment - it is a living document.

---

## v0.1 - *The Fragrant Flower Blooms With Dignity* (released)

> Initial release. Establishes the framework foundation: full Havoc rebrand, new Linux agent, loot manager, Python API, Mugen UI.

- [x] **Full Havoc -> Mugen rebrand** - manga theme, name, Python module
- [x] **Themes** - Mugen theme (sakura pink) + Havoc Classic (Dracula), switchable from navbar, persisted via QSettings
- [x] **Tengu** - Linux agent in C, HTTP/HTTPS, base commands (shell, fs, ps, net, socks5)
- [x] **Tengu - Network recon** - `netstat` (/proc/net/tcp), `arp` (/proc/net/arp), `route` (/proc/net/route), no external binary
- [x] **Tengu - Screenshot** - `scrot` (X11) / `grim` (Wayland) / `import` (ImageMagick)
- [x] **Tengu - whoami** - uid/euid/gid, groups, capabilities, sudo -ln, TTY, shell
- [x] **Tengu - Keylogger** - raw `/dev/input/eventX` input, shift/caps/backspace handled
- [x] **Tengu - Port scanner** - TCP connect scan IP or CIDR, port list/range, 64 parallel conns, no external binary
- [x] **Tengu - Credential harvester** - SSH keys, history, AWS/GCP/Azure tokens, git, docker, kube, pgpass, /etc/shadow, env vars
- [x] **Tengu - Process memory scan** - `procdump`, scan /proc/pid/mem without ptrace, password/token/JWT/PEM/AKIA patterns, dedup
- [x] **Tengu - In-memory ELF execution** - `memfd`, memfd_create + execve /proc/self/fd, zero bytes written to disk
- [x] **Tengu - Persistence** - `persist cron` / `persist systemd` / `persist bash`
- [x] **Tengu - HTTP User-Agent** - configurable in payload generator, embedded at compile time
- [x] **Tengu - `info` + `help`** - local session metadata, tabular help with Python commands
- [x] **ELF BOF loader** - in-process execution of x86_64 `.o` files with full BeaconAPI
- [x] **Explorer UI for Tengu** - Process List + File Explorer in the Qt client
- [x] **Agent ID prefixes** - `DN-XXXXXXXX` for Demon, `TU-XXXXXXXX` for Tengu
- [x] **Loot Manager - Credentials** - credentials tab with SQLite persistence and Python API; Add/Edit/Remove buttons in a centered bottom bar; persistence fix (credentials reload correctly after server restart)
- [x] **Loot - Image Viewer** - inline viewer in the loot panel, zoom, fit, save, PNG auto-detect
- [x] **Session Notes & Tags** - free-form annotations, tags visible as column, SQLite persistence
- [x] **Python API** - `mugen` module, `RegisterTenguCommand`, `RegisterCommand(agent="Tengu")`, global `Packer`, `import havoc` compat
- [x] **`mugen.Tengu` class** - Python class for Tengu sessions: `ConsoleWrite` (INFO/ERROR/TASK) and `Command` (BOF dispatch via `TenguCmds`); prerequisite for Python modules targeting Tengu agents
- [x] **`make rebuild`** - recompile teamserver + client without wiping the cmake cache
- [x] **Map View** - world map, ip-api.com geolocation, live (pink) / dead (grey) dots
- [x] **Dashboard** - v0.1 only; **removed v0.3.1** (redundant with session table + Ops; see Phase 3)
- [x] **Session Health Countdown** - live countdown to next beacon, color-coded green/yellow/red
- [x] **Console Search** - Ctrl+F, highlight, navigation, n/total counter, Escape to close
- [x] **Session Table Query Filter** - space-separated tokens (implicit AND), named fields (type:/user:/ip:/etc.)
- [x] **Desktop Notifications** - tray icon + toast on every new agent check-in
- [x] **Tengu - Reverse port forward** - `rportfwd add/rm/list`, bidirectional internal relay without SOCKS5
- [x] **DNS C2 transport** - TXT record polling, frames base32-encoded in QNAME labels
- [x] **DoH C2 transport** - same DNS protocol over HTTPS POST `/dns-query`, Content-Type: application/dns-message
- [x] **TCP cross-platform** - Demon parent listens on TCP, child (Demon or Tengu) connects outbound; works Windows -> Linux
- [x] **ChaCha20 application-layer encryption** - encrypt Tengu frames before sending regardless of transport (HTTP, DNS, DoH, TCP); key generated at payload build time, negotiated at init with the teamserver
- [x] **Tengu - Kill date + working hours** - self-destruct after a configurable date, beacon only within a defined time window
- [x] **DEADBEEF magic bytes randomization** - replace hardcoded value at payload generation (`commands.go`, `Defines.h`)
- [x] **djb2 HASH_KEY randomization** - generate a different key per build instead of the fixed value (`Win32.h`)
- [x] **Module auto-loader** - load all `.py` from `~/.mugen/modules/` at startup
- [x] **Tengu - Live privilege escalation detection** - `whoami` updates `euid`-based username in session table and graph in real-time; triggers `UpdateSession` event on change
- [x] **Session graph edge labels** - graph links display `ListenerName [TYPE]` (e.g. `http01 [HTTPS]`) for listener edges and `pivot` for SMB pivot edges; applies to both Demon and Tengu
- [x] **Tengu - Sleep obfuscation** - memory encryption during sleep, inspired by eclipse/pendulum (Ekko Linux port); encrypt rwx segments between check-ins
- [x] **Artifact strings cleanup** - remove/randomize identifiable strings (`demon.x64.dll`, visible exported function names, etc.)
- [x] **Tengu - String obfuscation** - XOR compile-time obfuscation of hardcoded strings in the Tengu binary
- [x] **Proxy support** - HTTP_PROXY / HTTPS_PROXY env awareness, NTLM proxy auth (Demon + Tengu)
- [x] **Tengu - Privilege escalation recon** - SUID/SGID scan, sudo -l, writable PATH, capabilities

---

## v0.2 - general improvements + operational capabilities

> v0.1 and v0.2 are general improvement releases. Goal: make the framework solid and operational before tackling the big items.

### Network evasion (high priority)

- [x] **Malleable C2 profile for Tengu** - configurable HTTP headers, URIs, user-agent per profile (like Demon)
- [x] **JA3/JA3S fingerprint randomization** - rotate TLS client hello parameters to avoid static signatures. Tengu uses libcurl: this is a TLS-stack project, not a new implant command.
- [x] **Domain fronting** - `HostHeader` in listener UI, `.yaotl`, and Beacon Builder (Demon + Tengu); embedded as `Host:` on the wire while `Hosts` stays the connect target.

### Tengu (Linux agent)

The implant stays focused: C2, filesystem, exec, pivot, plus **core** commands in [`core-operator-commands.md`](docs/architecture/core-operator-commands.md). Extended Linux SA lives in **Modules** under `tengu/` (migrating from legacy `TenguSA/` layout): Python + `ObjectFiles/*.o`. Operators type `nsdetect`, not `bof nsdetect.x64.o`. Do not add persist / privesc / escape variants to `tengu.h`. Do not duplicate core `whoami` / `ps` as BOFs when the implant already provides them.

**TenguSA (Modules)**

- [x] **TenguSA module** - `RegisterTenguCommand` + ELF BOFs. Already ships `sysinfo`, `who`, `lsmod`, `suidscan`, `capsdump`, `nsdetect`, `sshagent`.
- [x] **Legacy implant SA → TenguSA** - `netstat`, `arp`, `route`, `ifconfig`, `harvest`, `privesc`, `portscan` removed from implant/teamserver built-ins; operators use module commands + BOFs.
- [x] **`ssh-list`** - inventory of `~/.ssh` (names, perms, `authorized_keys` comments, `known_hosts` hosts). Does not dump private keys (`harvest`) and does not scan agent sockets (`sshagent`).
- [x] **`cron-list`** - user crontab, `/etc/crontab`, `/etc/cron.d`, systemd user timers. Does not install persist (`persist cron`).
- [x] **More TenguSA BOFs** as gaps show up (SSH spray, persist helpers, container escapes). Not clones of existing commands.

**PTY and jobs**

- [x] **PTY for `shell`** - `shell` runs on a real PTY (`posix_openpt`), so `isatty`, sudo/su prompts, and stderr work. 120s cap then SIGKILL so a hung `sudo` does not freeze the implant. Interactive stdin across check-ins is the next item (pairs with long-running jobs).
- [x] **Interactive PTY session** - `pty start` / send / stop so `passwd` and `sudo` can take a password on a later check-in without blocking the beacon loop.
- [x] **Long-running jobs** - a BOF or `portscan` must not freeze the beacon loop. Fork-and-run (or equivalent) so check-ins continue.
- [x] **Tengu as TCP pivot parent** - `pivot tcp listen <port>` already starts a Linux parent. Polish is docs / graph, not a new protocol.

**Lateral and persist (BOFs / first-class jump, not new `TENGU_*` persist commands)**

- [x] **SSH jump** - use a harvested key (or agent) to drop a Tengu on another host and get a new session in the table. This is the Linux psexec. Spray stays a BOF, not a core command.
- [x] **SSH spray BOF** - try keys/users against a list; prints hits. Does not register a session.
- [x] **Persistence BOFs** - `LD_PRELOAD`, `/etc/profile.d`, XDG autostart. cron / systemd / bash stay in the implant (v0.1). Do not add more persist methods to `tengu.h`.
- [x] **Container escape BOFs** - optional, separate from detection. Not in the implant (CVEs rot). Shipped generic `escape-vectors` BOF (preconditions only); no per-CVE exploits in-tree.

**Deploy**

- [x] **Minimal ELF stager** - small HTTP(S) dropper that pulls the full Tengu. Today the operator drops the whole implant. (Cross-platform stager in v0.3 can reuse this.)

### Demon (Windows agent)

- [x] **Crystal Palace loader integration** - modular evasion layer via [Crystal-Havoc](https://github.com/calv004/Crystal-Havoc) (Calvin Roth, MIT), decoupled from the Demon implant core; operators plug it in if they need it. **CrystalPalaceKit**: builder flag exports `.core.dll`, disables implant syscall/spoof preset, `DEMON_CRYSTAL_PALACE_COMPAT` GetProcAddress hooks; see `payloads/CrystalPalaceKit/README.md` (link step stays external).
- [x] **Custom reflective loader** - replace the Havoc-inherited reflective loader with a clean Mugen implementation. **`ReflectiveLoaderKit/Common/`** owns stage-0 + inject map (`MugenApiResolve`, `MugenMapShellcode`, `MugenReflectiveMap`, `MugenProtectSections`, `MapperUtil`); `KaynLoader` export kept for inject compat; rebuild `./scripts/rebuild-loader-stubs.sh`; hash parity `loader_hash_test.go`; VM optional `./scripts/run-mugen-shellcode-vm.sh`.
- [x] **PIC shellcode conversion** - Demon as **Windows Shellcode** for external loaders/crypters: PIC stage-0 + reflective core (`stub||PE`), layout validation/sidecars (`shellcode_layout.go`), `split-shellcode-bin.sh`, `entry_offset=0`; core PE may still carry an import directory until flat agent lands in v0.3.
- [x] **ChaCha20 application-layer encryption** - encrypt Demon frames before sending regardless of transport, matching what Tengu already has; key generated at payload build time
- [x] **In-memory .NET assembly execution** - `execute-assembly` / `dotnet inline-execute` (CLR in-process, named pipe); **`execute-assembly --fork`** reflective `DotnetHost.dll` in sacrificial process (`DotnetFork.c`, `payloads/DotnetHost/`).
- [x] **Token vault** - store multiple stolen tokens in-memory (named), switch between them without returning to the source process, list with privilege level; auto-impersonate on child spawn; `make_token` from credentials without touching LSASS. Vault + `token make`/`steal`/`impersonate`/`find` inherited from Havoc; v0.2 adds **`token label`**, integrity + label columns in `token list`, spawn-via-vault when impersonating (`Win32.c` `CreateProcessWithTokenW`).

### Arsenal Kit

- [x] **Artifact Kit** - customizable shellcode runner/loader templates (EXE, DLL, shellcode format) selectable at build time; today the builder always produces the same format. **Windows Shellcode** builds pick `ArtifactTemplate` (default/kayn/custom stub under `payloads/ArtifactKit/`). EXE/DLL formats unchanged; more stub variants can be dropped in without code changes.
- [x] **Sleep Mask Kit** - pluggable sleep obfuscation interface for Demon; swap the inherited Havoc implementation with a custom one per operator (Foliage, Cronos, or custom). Central `ParseSleepMaskTechnique` + `payloads/SleepMaskKit/` docs; **Cronos** alias; runtime `config` sleep technique unchanged; fix jmp-rax gadget mapped to bypass field.

### Python API / Modules

- [x] **Linux SA modules** (legacy path `TenguSA/`) - Python + ELF BOFs; target layout `Modules/tengu/…` per core-operator-commands doc
- [x] **`mugen.AgentInfo(agent_id)`** - expose full session metadata to scripts
- [x] **`mugen.OnTaskComplete(agent_id, callback)`** - callback triggered when a task completes
- [x] **`mugen.AddContextMenu(label, handler)`** - add right-click entries from a script

### Resource Manager

- [x] **Server-side file storage** - upload executables, BOFs, and scripts to the teamserver once (`data/resources/`), list/delete from the client, reference by name in commands (`execute-assembly Rubeus`) instead of sending bytes inline every time
- [x] **Download** - retrieve any stored file from the teamserver to local disk via a save dialog; only the requesting operator receives the file
- [x] **Overwrite protection** - uploading a file whose name already exists prompts for confirmation before replacing
- [x] **Search bar** - real-time filter on name, kind, and date; useful when many files are stored
- [x] **Reference by name** - `bof`, `inline-execute`, `memfd`, and `execute-assembly` accept a bare filename; the teamserver resolves it to the full path automatically for both Tengu and Demon
- [x] **Uploader column** - tracks which operator uploaded each file; visible in the resource table
- [x] **SHA-256 integrity** - hash computed server-side at upload time, stored in DB, shown as tooltip on the filename
- [x] **Context menu** - right-click any row for Download / Delete actions without requiring a prior selection

### Client UI

- [x] **Split console view** - two agent consoles side by side
- [x] **Actions button** - quick-action menu next to the session table filter (Beacon Builder, Process List, File Explorer)
- [x] **Session table column customization** - hide/reorder columns, persist layout
- [x] **Payload builder UX** - live config preview, one-liner copy-paste generator
- [x] **Certificate pin viewer** - display teamserver TLS fingerprint in the connection dialog (the teamserver already logs `TLS SHA-256` at startup)
- [x] **Multi-select sessions + bulk actions** - select multiple agents and send a command to all (shell, sleep, kill)
- [x] **Bulk actions expansion** - extend multi-select beyond shell / sleep / kill: set tag, set alias, mark dead, sleep with jitter
- [x] **Persistent task history** - all commands and their output are stored in SQLite (TS_TaskHistory), survive restart/reconnect; dedicated History tab per agent with: output search, comment, delete
- [x] **Task status** - each task has a status (queued / sent / processing / completed / error) with timestamp and duration, visible in the agent console and as a per-agent list; operators can see whether a command is waiting on the next beacon or already done
- [x] **Tasks widget** - View → Ops → Tasks: live table of every task across all agents (status, agent, alias, operator, command, duration); filterable, double-click opens the agent console
- [x] **Ops hub** - View → Ops is a single tab with an internal navbar (Screenshots, Credentials, Downloads, Resources, Tasks, Networking); replaces the separate View entries
- [x] **Loot screenshots & downloads persistence** - stored under `data/loot/agents/`, restored to Ops when an operator connects, survive teamserver restart; timestamped folders from older runs are migrated
- [x] **Loot Download / Delete** - Ops → Screenshots and Downloads have Download (save to the operator machine) and Delete (remove from the teamserver); also in the row context menu
- [x] **File transfer progress** - progress bar and size estimate for uploads and downloads
- [x] **Agent aliasing** - assign a short human-readable name to an agent (e.g. `dc01-system`), shown in the session table alongside the ID; stored teamserver-side so every operator sees it, and it survives reconnects and server restarts
- [x] **Alias in console tab titles** - console tabs currently show `[TU-xxxx] user/host` and ignore the alias; when an alias is set, the tab should display it (e.g. `[dc01-system] user/host`)
- [x] **Notes & tags teamserver-side** - notes and tags are stored in the local client SQLite today, so other operators never see them; persist them on the teamserver like aliases, shared across operators and surviving reconnects
- [x] **Remove Map View** - drop the geolocation map (ip-api.com); unused in operations and leaks the operator IP to a third party
- [x] **Split console reuse** - split view reuses the existing session consoles so local command history, focus, and task state stay in sync
- [x] **Hide callback** - right-click Hide parks an agent out of the session table and graph without killing it; **View → Ops → Callbacks** lists every agent (including hidden) and can Show it again

### Networking (agent right-click)

- [x] **SOCKS5 proxy** - right-click an agent -> Networking -> SOCKS5 -> Start.../Stop, starts/stops a local SOCKS5 listener on the teamserver that tunnels traffic through the agent; persists across server restarts
- [x] **Port forwarding** - right-click -> Networking -> Port Forward -> Add.../Remove..., binds a local port and forwards connections to a remote host:port through the agent (reverse port forward); persists across server restarts
- [x] **SOCKS manager window** - Actions -> SOCKS Manager: global view of all active SOCKS5 tunnels across all agents (agent ID, local port), with a Stop button per entry
- [x] **Port forward manager window** - Actions -> Port Forward Manager: global view of all active port forwards across all agents (agent ID, local port, remote host:port), with a Remove button per entry

---

## v0.3 - *The Girl Downstairs* (in development)

Branch: `develop/v0.3/the-girl-downstairs`

**Living technical article (site):** [mugenframework.github.io/docs/v0.3/technical-article](https://mugenframework.github.io/docs/v0.3/technical-article) — update there as v0.3 ships; checkbox list stays in this ROADMAP.

**North star:** operational trust - inherited architecture is acceptable only if it is **reliable and defensible**. New features and large Havoc rewrites wait behind foundations (external review + project consensus).

**Release tag v0.3.0 when:** no known P0 client crash paths; teamserver auth hardened; **published C2 crypto audit** (findings + plan, not necessarily full AEAD ship); E2E demo script with check-in; Windows lab reproducible; DB/profile migration story documented; Python modules (`MugenFramework/Modules`) still work. Non-blockers ship in v0.3.x.

**Explicitly out of v0.3:** macOS agent; **dropping Python**; **big-bang Havoc replacement** (incremental only).

### How we prioritize (maps to phases)

| Phase | Theme | Mugen focus in v0.3 |
|-------|--------|---------------------|
| 1 | Core stability | Client + operator WS, auth, persistence, E2E, migrations |
| 1b | C2 crypto audit | Tengu/Demon framing: integrity, replay, key lifecycle (P0) |
| 2 | Architecture | Multi-agent capabilities, task/event model, teamserver concurrency (start) |
| 3 | Operator UX | Attribution, timeline, workspace direction (stretch in v0.3) |
| 4 | Extensibility | Language-agnostic extension API; Go as reference SDK, not sole runtime |
| 5 | Ecosystem | Client CI, dev lab stack, contributor docs (v0.3.x / v0.4) |

---

### Phase 1 - Core stability (v0.3.0)

**Client operator websocket** (PR #62, #65)

- [x] **WebSocket keepalive** - Qt `ping` every 45s
- [x] **Packager ready before dispatch**
- [x] **DecodePackage lifecycle**
- [x] **Exception boundaries** on receive path

**Teamserver operator websocket** (PR #64)

- [x] **Ping / read deadline** - `ws_operator.go`
- [x] **Invalid package handling**
- [x] **Dispatch panic barrier** + `ws_operator_test.go`

**Teamserver operator auth and HTTP surface**

- [x] **Per-IP auth backoff** - failed operator logins (memory-only, decay; `operator_auth_backoff.go`)
- [x] **Operator password storage** - `PasswordKDF` (Argon2id over SHA3 login hash); legacy `Password` plaintext still works; `mugen operator hash-password`
- [x] **HTTP listener audit** - [`docs/security/http-listener-audit.md`](docs/security/http-listener-audit.md) (camouflage, sizes, errors, rate limit 180/min/IP); [`reverse-proxy-agent.md`](docs/operations/reverse-proxy-agent.md) (XFF / `BehindRedir`)
- [x] **Per-session operator KEX** - X25519 + HKDF au login (`OperatorKEX*Pub`), enveloppes WS ChaCha20-Poly1305 (`Enc`) après auth ; profil `RequireOperatorSessionKEX` ; client Qt + teamserver

**Teamserver reliability (multi-operator)** - no silent task loss

- [x] **Task durability** - [`docs/operations/task-durability.md`](docs/operations/task-durability.md) + tests `TS_TaskHistory` / status machine; **JobQueue replay** via `JobWire` (schema v2, rejeu `queued` + rewind `sent`)
- [x] **Concurrent session handling** - `jobQueueMtx` on `JobQueue`/`Tasks`; [`docs/operations/concurrent-operators.md`](docs/operations/concurrent-operators.md)
- [x] **Reconnect semantics** - kick stale WS same username on login ([`operator-reconnect.md`](docs/operations/operator-reconnect.md)); event replay still full sync
- [x] **Dead agent policy** - `Died` clears queue + `TaskFailOpenForAgent`; [`docs/operations/dead-agent-policy.md`](docs/operations/dead-agent-policy.md)

**Persistence and migrations**

- [x] **Versioned DB schema** - `TS_Meta.schema_version` + `SchemaVersionCurrent` (`pkg/db/schema.go`); legacy → v1 migrate
- [x] **Backup before migrate** - auto `*.pre-migrate-*.bak` on upgrade + [`docs/operations/db-migrate.md`](docs/operations/db-migrate.md)
- [x] **v0.2 gap closure** - [`docs/UPGRADE-v0.3.md`](docs/UPGRADE-v0.3.md) (notes/tags teamserver-side, Tengu ChaCha20Key + re-check-in)

**Quality**

- [x] **Teamserver CI** - [`teamserver-test.yml`](.github/workflows/teamserver-test.yml) : `scripts/e2e-smoke.sh` (ts-test, WS/tâches, golden Tengu AEAD C)
- [x] **E2E demo script** - `make e2e-demo` / `scripts/e2e-demo.sh` = `e2e-smoke` (ts-test, WS, Demon/Tengu handlers INIT/GET_JOB, AEAD golden C) ; **labo binaire réel** documenté en fin de script (hors CI)
- [x] **Client CI** - [`.github/workflows/client-build.yml`](.github/workflows/client-build.yml) (`make client-compile` MinGW+Qt5)
- [x] **Integration tests** - operator login WS; task DB lifecycle; Demon HTTP GET_JOB (`demon_http_roundtrip_test.go`); Tengu INIT HTTP (`tengu_init_http_test.go`); client UI E2E still open

---

### Phase 1b - C2 protocol and cryptography audit (P0 critical)

Tengu docs describe ChaCha20 with 12-byte nonces; **stream encryption alone is not authenticated encryption**. Audit code paths (Tengu, Demon, listeners), then decide design.

- [x] **Audit report** - [`docs/security/c2-crypto-audit.md`](docs/security/c2-crypto-audit.md) (integrity, auth, replay, keys, desync)
- [x] **Build-time key risk** - covered in audit (Tengu runtime key + INIT cleartext; Demon registration prefix; profile secrets)
- [x] **Target design** - ChaCha20-Poly1305 v2 frame + matrix in [`c2-crypto-audit.md`](docs/security/c2-crypto-audit.md)
- [x] **Implement MVP hardening** - **Tengu/Demon AEAD v2** ; **INIT PSK** partagé Tengu+Demon + réponse INIT Tengu chiffrable ; legacy cleartext si PSK absent

---

### Phase 2 - Architecture (v0.3.x, not full Havoc rewrite)

**Multi-agent contract** - UI and teamserver must not assume every agent has BOF, SOCKS, or file browser.

- [x] **Capability model** (first brick) - wire tokens + teamserver derivation; see [`agent-capabilities.md`](docs/architecture/agent-capabilities.md)
- [x] **Client gating** (first brick) - session table/graph context menus driven by capabilities (legacy magic fallback)
- [x] **Core operator commands v1** (first slice) - shared vocabulary doc; lean Demon built-in `whoami`; Tengu session-sync `whoami` unchanged; SA extended `whoami-all` in Modules
- [x] **Client help UX** (first slice) - Demon `help` sections Core / Platform / Modules; Tengu help labels + core line; `MUGEN_MODULES` tree auto-load
- [x] **Modules repo partition** - all packs under `demon/` and `tengu/`; `shared/template` for authoring (MugenFramework/Modules `main`)
- [x] **Protocol version field** - sent on new session; client + teamserver compatibility classification (`protocol_version.go`, Qt warn on newer wire)
- [x] **External agent SDK (MVP)** - [`docs/architecture/external-agent-sdk.md`](docs/architecture/external-agent-sdk.md)
- [x] **Demon protocol document** - [`docs/architecture/demon-protocol.md`](docs/architecture/demon-protocol.md)

**Task / execution / event model** (extends v0.2 task statuses)

- [x] **Task vs execution vs event** - [`docs/architecture/task-execution-event.md`](docs/architecture/task-execution-event.md); telemetry `Info` no longer auto-completes tasks
- [x] **Idempotent task completion** - terminal tasks ignore duplicate console output (`TaskIsTerminal`, `noteTaskConsole` guard)
- [x] **Operator attribution on tasks** - `Operator` on `TS_TaskHistory`, Tasks widget + broadcasts (v0.2+)
- [x] **Server timestamps** - `TaskServerTimeUTC`; `CreatedAt`/`SentAt`/`CompletedAt` on broadcasts ([`task-durability.md`](docs/operations/task-durability.md))
- [x] **Retention** - [`docs/operations/task-retention.md`](docs/operations/task-retention.md) + `AgentRemove` does not delete history

**Teamserver structure** (incremental refactors, tests required)

- [x] **Event log direction** - [`docs/architecture/event-log-direction.md`](docs/architecture/event-log-direction.md)
- [x] **Havoc inheritance map** - [`docs/architecture/havoc-inheritance-map.md`](docs/architecture/havoc-inheritance-map.md)

---

### Phase 3 - Operator experience (v0.3.1+ / v0.4)

- [x] **Operator presence and attribution** in shared consoles - `Operator` on Demon/Tengu console JSON; teamserver chat login/logout
- [x] **Global and per-agent timeline** - `TS_OperatorEvent` (schema v3), Ops → Timeline, packager `0xD`
- [x] **Workspace / engagement** - [`docs/architecture/workspace-engagement.md`](docs/architecture/workspace-engagement.md) (design)
- [x] **Remove Dashboard** - drop client tab, View menu entry, and `DashboardWidget` (operational counts live in session table + Ops)
- [x] **Menubar icons** - [`docs/architecture/client-main-nav.md`](docs/architecture/client-main-nav.md); SVG icons on Mugen/View/Attack menus (no extra session nav bar)
- [x] **Smarter session graph** - [`docs/architecture/session-graph-topology.md`](docs/architecture/session-graph-topology.md) (confirmed vs observed/broken pivot links + `PivotLinks` wire)

---

### Phase 4 - Extensibility (v0.3.x / v0.4)

**Extension system** (teamserver and client are separate trust domains)

- [ ] **Mugen Core API contract** - events, sessions, tasks, storage, permissions (language-agnostic)
- [ ] **Go reference SDK** - supported path for teamserver modules; not a Python replacement mandate
- [ ] **Python retained** - `import mugen` / Modules repo stay first-class; bindings documented
- [ ] **Extension manifests** - name, version, permissions, dependencies (design)
- [ ] **Operator plugins vs agent extensions** - separate load lifecycles and permission models

**Implants and delivery** (after crypto audit)

- [ ] **Flat PIC Demon** - `payloads/Demon/docs/PIC.md`
- [ ] **Cross-platform HTTP stager** - generalize Tengu stager pattern

---

### Phase 5 - Ecosystem (v0.4+)

- [ ] **Docker compose lab** + one-line install script
- [ ] **Reproducible release builds** - artifact verification checklist
- [ ] **Architecture docs** + contribution guide + security disclosure policy
- [ ] **Dev environment** - contributor can run teamserver + client + test agent without manual guesswork
- [ ] **Multi-teamserver client** - one UI, many connections
- [ ] **gRPC automation transport** (optional) - WebSocket remains default for Qt UI

---

## Ongoing / Maintenance

- [ ] **C2 crypto** - track Phase 1b findings until closed
- [ ] **Teamserver HTTP/auth** - rolling review as handlers change
- [ ] **Client memory** at high session count (> 500)
- [ ] **`.yaotl` compatibility** - version field, migration notes each release
- [ ] **Concurrency tests** - teamserver under multi-operator load (stretch)

---

## Release Names

Mugen release names are titles of romance manga.

| Version | Name | Status |
|---------|------|--------|
| v0.1 | *The Fragrant Flower Blooms With Dignity* | Released |
| v0.2 | *My Dress-Up Darling* | Released |
| v0.3 | *The Girl Downstairs* | In development (`develop/v0.3/the-girl-downstairs`) |
