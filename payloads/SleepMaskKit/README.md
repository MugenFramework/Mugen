# Sleep Mask Kit (Demon)

Demon sleep obfuscation is selected at **payload build** (embedded in `CONFIG_BYTES`) and can be changed at runtime with `config sleep-technique <n>` (`COMMAND_CONFIG` / `CONFIG_IMPLANT_SLEEP_TECHNIQUE`).

| Beacon Builder / profile name | Demon id | Implementation |
|------------------------------|----------|----------------|
| `WaitForSingleObjectEx` | 0 | Plain sleep (no mask) |
| `Ekko` | 1 | Timer + APC ROP chain (`Obf.c`) |
| `Cronos` | 1 | Alias for Ekko |
| `Zilean` | 2 | Variation of Ekko chain |
| `Foliage` | 3 | Foliage APC path (`FoliageObf`) |

**Jump gadgets** (Ekko/Zilean only): `Sleep Jmp Gadget` → `None`, `jmp rax`, `jmp rbx`.

**Stack duplication**: optional stack spoof during masked sleep when a mask technique ≠ plain.

## Custom masks

Adding a new technique requires a new id in `SleepObf.h`, a branch in `SleepObf()` / `Obf.c`, and an entry in `builder.ParseSleepMaskTechnique()`. External BOF-style plug-ins are not loaded at runtime; fork the Demon `Obf.c` path or contribute a new built-in id.

Profiles may set `SleepTechnique` in `.yaotl` (same strings as the table above).