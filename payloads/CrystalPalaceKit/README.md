# Crystal Palace Kit (Mugen × Crystal-Havoc)

[Crystal-Havoc](https://github.com/calv004/Crystal-Havoc) wraps the **raw Demon DLL** with callstack spoofing and indirect syscalls. Mugen keeps the implant core separate: you build a shellcode payload here, then link the extracted DLL in Crystal-Havoc.

## Build in Mugen

1. Payload format: **Windows Shellcode**
2. Enable **CrystalPalace** in the Beacon Builder config:
   - Disables Demon **Indirect Syscall** and **Stack Duplication** (Crystal Palace provides these)
   - Sets compile flag `DEMON_CRYSTAL_PALACE_COMPAT` (Kernel32 and runtime modules resolve via `GetProcAddress` for IAT hooks)
3. Generate the payload. The teamserver writes:
   - `your.bin` — full shellcode (Artifact Kit stub + Demon DLL)
   - `your.core.dll` — raw Demon DLL only

The build log prints the **artifact stub size** (bytes). Use that as the `skip=` offset when stripping the loader manually:

```sh
# Example: stub size from build log = 1535
dd if=your.bin of=core-from-bin.dll bs=1 skip=1535
# should match your.core.dll byte-for-byte
```

## Link in Crystal-Havoc

Clone [Crystal-Havoc](https://github.com/calv004/Crystal-Havoc) and follow its README:

```sh
./dist/link loader/loader.spec your.core.dll crystal_mugen.bin
```

Inject `crystal_mugen.bin` with your preferred loader. Mugen does not vendor Crystal Palace; operators opt in per engagement.

## Notes

- Do not enable Demon indirect syscalls / stack spoof when using Crystal Palace (the builder preset disables them if **CrystalPalace** is checked).
- ChaCha20 transport encryption and Sleep Mask Kit remain independent of Crystal Palace.