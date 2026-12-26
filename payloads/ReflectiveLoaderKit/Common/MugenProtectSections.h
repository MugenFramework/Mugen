#ifndef MUGEN_PROTECT_SECTIONS_H
#define MUGEN_PROTECT_SECTIONS_H

#include <windows.h>

typedef NTSTATUS ( NTAPI * MUGEN_FN_NT_PROTECT )(
    HANDLE  ProcessHandle,
    PVOID * BaseAddress,
    PSIZE_T RegionSize,
    ULONG   NewProtect,
    PULONG  OldProtect
);

/* Optional .text span for Demon sleep mask (stage-0 shellcode path). */
typedef struct
{
    PVOID TxtBase;
    DWORD TxtSize;
} MUGEN_TEXT_SPAN, * PMUGEN_TEXT_SPAN;

VOID MugenProtectMappedSections(
    MUGEN_FN_NT_PROTECT     NtProtect,
    PVOID                   MappedBase,
    PIMAGE_SECTION_HEADER   Sections,
    DWORD                   SectionCount,
    DWORD                   VirtualBias,
    PMUGEN_TEXT_SPAN        TextSpanOut
);

#endif