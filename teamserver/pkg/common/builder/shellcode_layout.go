package builder

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrShellcodeTooSmall   = errors.New("shellcode payload too small")
	ErrPEMagicNotFound     = errors.New("PE MZ signature not found after stub")
	ErrPEOffsetMismatch    = errors.New("PE header not immediately after artifact stub")
	ErrInvalidPEOffset     = errors.New("invalid PE at offset")
)

// ShellcodeLayout describes a Windows Shellcode build (PIC stub || reflective Demon PE).
type ShellcodeLayout struct {
	StubBytes    int
	CoreBytes    int
	TotalBytes   int
	PEOffset     int
	ArtifactTpl  string
	ImportDescs  int // non-zero => reflective PE core (flat PIC not yet)
}

// LocatePEHeader finds the first MZ signature at or after searchFrom.
func LocatePEHeader(data []byte, searchFrom int) (int, error) {
	if searchFrom < 0 {
		searchFrom = 0
	}
	for i := searchFrom; i < len(data)-1; i++ {
		if data[i] == 'M' && data[i+1] == 'Z' {
			return i, nil
		}
	}
	return -1, ErrPEMagicNotFound
}

// ValidateShellcodeLayout checks stub||PE layout for Windows shellcode payloads.
func ValidateShellcodeLayout(combined []byte, stubLen int) (ShellcodeLayout, error) {
	lay := ShellcodeLayout{StubBytes: stubLen, TotalBytes: len(combined)}
	if stubLen < 1 || len(combined) <= stubLen+64 {
		return lay, ErrShellcodeTooSmall
	}
	off, err := LocatePEHeader(combined, stubLen)
	if err != nil {
		return lay, err
	}
	if off != stubLen {
		return lay, fmt.Errorf("%w: stub=%d pe=%d", ErrPEOffsetMismatch, stubLen, off)
	}
	if err := sanityCheckPE(combined, off); err != nil {
		return lay, err
	}
	lay.PEOffset = off
	lay.CoreBytes = len(combined) - off
	lay.ImportDescs = countPEImportDescriptors(combined[off:])
	return lay, nil
}

// countPEImportDescriptors returns IMAGE_DIRECTORY_ENTRY_IMPORT descriptor count (0 if absent).
func countPEImportDescriptors(peImage []byte) int {
	if len(peImage) < 0x40 {
		return 0
	}
	eLfanew := int(binary.LittleEndian.Uint32(peImage[0x3C:]))
	if eLfanew <= 0 || eLfanew+0x108 > len(peImage) {
		return 0
	}
	// Optional header starts at e_lfanew + 24; data directories at +96 for PE32+ (magic 0x20B)
	optMagic := binary.LittleEndian.Uint16(peImage[eLfanew+0x18:])
	var importRVA uint32
	if optMagic == 0x20B {
		importRVA = binary.LittleEndian.Uint32(peImage[eLfanew+0x18+0x70:])
	} else if optMagic == 0x10B {
		importRVA = binary.LittleEndian.Uint32(peImage[eLfanew+0x18+0x60:])
	} else {
		return 0
	}
	if importRVA == 0 {
		return 0
	}
	off := rvaToFileOffset(peImage, importRVA)
	if off < 0 {
		return 0
	}
	n := 0
	for off+20 <= len(peImage) {
		nameRVA := binary.LittleEndian.Uint32(peImage[off+12:])
		if nameRVA == 0 {
			break
		}
		n++
		off += 20
	}
	return n
}

func rvaToFileOffset(pe []byte, rva uint32) int {
	if len(pe) < 0x40 {
		return -1
	}
	eLfanew := int(binary.LittleEndian.Uint32(pe[0x3C:]))
	if eLfanew+0x18 > len(pe) {
		return -1
	}
	numSec := int(binary.LittleEndian.Uint16(pe[eLfanew+6 : eLfanew+8]))
	optSize := int(binary.LittleEndian.Uint16(pe[eLfanew+0x14 : eLfanew+0x16]))
	secTable := eLfanew + 0x18 + optSize
	for i := 0; i < numSec; i++ {
		sh := secTable + i*40
		if sh+40 > len(pe) {
			break
		}
		virt := binary.LittleEndian.Uint32(pe[sh+12 : sh+16])
		raw := binary.LittleEndian.Uint32(pe[sh+20 : sh+24])
		size := binary.LittleEndian.Uint32(pe[sh+16 : sh+20])
		if rva >= virt && rva < virt+size {
			return int(raw + (rva - virt))
		}
	}
	if rva < 0x1000 {
		return int(rva)
	}
	return -1
}

func sanityCheckPE(data []byte, mzOff int) error {
	if mzOff+0x40 > len(data) {
		return ErrInvalidPEOffset
	}
	eLfanew := int(binary.LittleEndian.Uint32(data[mzOff+0x3C:]))
	if eLfanew <= 0 || mzOff+eLfanew+4 > len(data) {
		return ErrInvalidPEOffset
	}
	if string(data[mzOff+eLfanew:mzOff+eLfanew+4]) != "PE\x00\x00" {
		return ErrInvalidPEOffset
	}
	return nil
}

// SplitShellcode returns stub and core PE slices.
func SplitShellcode(combined []byte, stubLen int) (stub, core []byte, err error) {
	lay, err := ValidateShellcodeLayout(combined, stubLen)
	if err != nil {
		return nil, nil, err
	}
	return combined[:lay.StubBytes], combined[lay.PEOffset:], nil
}

// writeShellcodeSidecars writes .stub.bin / .core.pe / .layout.txt next to the main payload path.
func writeShellcodeSidecars(outputPath string, lay ShellcodeLayout, stub, core []byte) error {
	base := strings.TrimSuffix(outputPath, filepath.Ext(outputPath))
	if err := os.WriteFile(base+".stub.bin", stub, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(base+".core.pe", core, 0o644); err != nil {
		return err
	}
	body := fmt.Sprintf("artifact_template=%s\nstub_bytes=%d\ncore_bytes=%d\ntotal_bytes=%d\npe_offset=%d\npe_import_descriptors=%d\nentry_offset=0\n",
		lay.ArtifactTpl, lay.StubBytes, lay.CoreBytes, lay.TotalBytes, lay.PEOffset, lay.ImportDescs)
	return os.WriteFile(base+".layout.txt", []byte(body), 0o644)
}