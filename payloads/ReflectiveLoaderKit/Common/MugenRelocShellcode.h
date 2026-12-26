#ifndef MUGEN_RELOC_SHELLCODE_H
#define MUGEN_RELOC_SHELLCODE_H

#include <windows.h>

#ifdef _WIN64
#define MUGEN_IMAGE_REL_TYPE IMAGE_REL_BASED_DIR64
#else
#define MUGEN_IMAGE_REL_TYPE IMAGE_REL_BASED_HIGHLOW
#endif

typedef struct
{
    WORD offset : 12;
    WORD type   : 4;
} MUGEN_IMAGE_RELOC, * PMUGEN_IMAGE_RELOC;

VOID MugenRelocHeaderBias( PVOID MappedImage, PVOID PreferredImageBase, PVOID BaseRelocDir, DWORD VirtualBias );

#endif