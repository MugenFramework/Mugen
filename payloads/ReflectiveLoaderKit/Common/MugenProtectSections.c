#include <MugenProtectSections.h>

VOID MugenProtectMappedSections(
    MUGEN_FN_NT_PROTECT     NtProtect,
    PVOID                   MappedBase,
    PIMAGE_SECTION_HEADER   Sections,
    DWORD                   SectionCount,
    DWORD                   VirtualBias,
    PMUGEN_TEXT_SPAN        TextSpanOut
)
{
    ULONG Protection    = 0;
    ULONG OldProtection = 0;

    for ( DWORD i = 0; i < SectionCount; i++ )
    {
        PVOID  SecMemory     = ( PVOID ) ( ( ULONG_PTR ) MappedBase + Sections[ i ].VirtualAddress - VirtualBias );
        SIZE_T SecMemorySize = Sections[ i ].SizeOfRawData;
        Protection           = 0;
        OldProtection        = 0;

        if ( Sections[ i ].Characteristics & IMAGE_SCN_MEM_WRITE )
            Protection = PAGE_WRITECOPY;

        if ( Sections[ i ].Characteristics & IMAGE_SCN_MEM_READ )
            Protection = PAGE_READONLY;

        if ( ( Sections[ i ].Characteristics & IMAGE_SCN_MEM_WRITE ) && ( Sections[ i ].Characteristics & IMAGE_SCN_MEM_READ ) )
            Protection = PAGE_READWRITE;

        if ( Sections[ i ].Characteristics & IMAGE_SCN_MEM_EXECUTE )
            Protection = PAGE_EXECUTE;

        if ( ( Sections[ i ].Characteristics & IMAGE_SCN_MEM_EXECUTE ) && ( Sections[ i ].Characteristics & IMAGE_SCN_MEM_WRITE ) )
            Protection = PAGE_EXECUTE_WRITECOPY;

        if ( ( Sections[ i ].Characteristics & IMAGE_SCN_MEM_EXECUTE ) && ( Sections[ i ].Characteristics & IMAGE_SCN_MEM_READ ) )
        {
            Protection = PAGE_EXECUTE_READ;
            if ( TextSpanOut )
            {
                TextSpanOut->TxtBase = SecMemory;
                TextSpanOut->TxtSize = ( DWORD ) SecMemorySize;
            }
        }

        if ( ( Sections[ i ].Characteristics & IMAGE_SCN_MEM_EXECUTE ) && ( Sections[ i ].Characteristics & IMAGE_SCN_MEM_WRITE ) && ( Sections[ i ].Characteristics & IMAGE_SCN_MEM_READ ) )
            Protection = PAGE_EXECUTE_READWRITE;

        NtProtect( ( HANDLE ) ( ULONG_PTR ) - 1, &SecMemory, &SecMemorySize, Protection, &OldProtection );
    }
}