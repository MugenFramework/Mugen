#include <MugenRelocShellcode.h>

VOID MugenRelocHeaderBias( PVOID MappedImage, PVOID PreferredImageBase, PVOID BaseRelocDir, DWORD VirtualBias )
{
    PIMAGE_BASE_RELOCATION pImageBR = ( PIMAGE_BASE_RELOCATION ) ( ( ULONG_PTR ) BaseRelocDir - VirtualBias );
    ULONG_PTR              OffsetIB = ( ULONG_PTR ) MappedImage - VirtualBias - ( ULONG_PTR ) PreferredImageBase;
    PMUGEN_IMAGE_RELOC     Reloc    = NULL;

    while ( pImageBR->VirtualAddress != 0 )
    {
        Reloc = ( PMUGEN_IMAGE_RELOC ) ( pImageBR + 1 );

        while ( ( PBYTE ) Reloc != ( PBYTE ) pImageBR + pImageBR->SizeOfBlock )
        {
            if ( Reloc->type == MUGEN_IMAGE_REL_TYPE )
            {
                *( ULONG_PTR * ) ( ( ULONG_PTR ) MappedImage + pImageBR->VirtualAddress + Reloc->offset - VirtualBias ) += OffsetIB;
            }
            else if ( Reloc->type != IMAGE_REL_BASED_ABSOLUTE )
            {
                __debugbreak();
            }

            Reloc++;
        }

        pImageBR = ( PIMAGE_BASE_RELOCATION ) Reloc;
    }
}