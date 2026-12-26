package builder

import "testing"

// Stubs (Shellcode/DllLdr) embed NTDLL_HASH 0x70e61753 — must match Demon HashEx wide on BaseDllName.
func TestStubNtdllModuleHashMatchesDemonHashEx(t *testing.T) {
	const want = uint32(0x70e61753)
	got := hashExWide("ntdll.dll", 5381)
	if got != want {
		t.Fatalf("hashExWide(ntdll.dll) = %#x, want %#x (stub NTDLL_HASH)", got, want)
	}
}

func TestStubSyscallExportHashes(t *testing.T) {
	checks := map[string]uint32{
		"LdrLoadDll":              0x9e456a43,
		"NtAllocateVirtualMemory": 0xf783b8ec,
		"NtProtectVirtualMemory":  0x50e92888,
	}
	for name, want := range checks {
		if got := hashExAscii(name, 5381); got != want {
			t.Fatalf("hashExAscii(%q) = %#x want %#x", name, got, want)
		}
	}
}