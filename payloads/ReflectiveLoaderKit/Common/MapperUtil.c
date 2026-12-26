/* Shared reflective-loader utilities (inject path; API hash via MugenApiResolve.c). */
#include <Core.h>
#include <MugenApiResolve.h>
#include <Native.h>
#include <ntdef.h>

NAKED LPVOID KaynCaller( PVOID StartAddress )
{
    asm(
        "start: \n"
        "xor rbx, rbx \n"
        "mov ebx, 0x5A4D \n"
        "loop: \n"
        "inc rcx \n"
        "cmp bx,  [ rcx ] \n"
        "jne loop \n"
        "xor rax, rax \n"
        "mov ax,  [ rcx + 0x3C ] \n"
        "add rax, rcx \n"
        "xor rbx, rbx \n"
        "add bx,  0x4550 \n"
        "cmp bx,  [ rax ] \n"
        "jne start \n"
        "mov rax, rcx \n"
        "ret \n"
    );
}

NAKED VOID Memcpy( PVOID Destination, PVOID source, SIZE_T Size )
{
    asm(
        "xor r10, r10 \n"
        "test r8, r8 \n"
        "jne copy1 \n"
        "ret \n"
        "copy1: \n"
        "dec r8 \n"
        "mov r10b, [rdx] \n"
        "mov [rcx], r10b \n"
        "inc rdx \n"
        "inc rcx \n"
        "test r8, r8 \n"
        "jne copy1 \n"
        "ret \n"
    );
}

PVOID KGetModuleByHash( DWORD ModuleHash )
{
    return MugenModuleByHash( ModuleHash );
}

FORCE_INLINE UINT32 CopyDotStr( PCHAR String )
{
    for ( UINT32 i = 0; i < KStringLengthA( String ); i++ )
    {
        if ( String[ i ] == '.' )
            return i;
    }
    return 0;
}

PVOID KGetProcAddressByHash( PINSTANCE Instance, PVOID DllModuleBase, DWORD FunctionHash, DWORD Ordinal )
{
    PIMAGE_NT_HEADERS       ModuleNtHeader          = NULL;
    PIMAGE_EXPORT_DIRECTORY ModuleExportedDirectory = NULL;
    SIZE_T                  ExportedDirectorySize   = 0;
    PDWORD                  AddressOfFunctions      = NULL;
    PDWORD                  AddressOfNames          = NULL;
    PWORD                   AddressOfNameOrdinals   = NULL;
    PVOID                   FunctionAddr            = NULL;
    UINT32                  Index                   = 0;

    ( void ) Ordinal;

    ModuleNtHeader          = RVA2VA( PIMAGE_NT_HEADERS, DllModuleBase, ( ( PIMAGE_DOS_HEADER ) DllModuleBase )->e_lfanew );
    ModuleExportedDirectory = RVA2VA( PIMAGE_EXPORT_DIRECTORY, DllModuleBase, ModuleNtHeader->OptionalHeader.DataDirectory[ IMAGE_DIRECTORY_ENTRY_EXPORT ].VirtualAddress );
    ExportedDirectorySize   = ModuleNtHeader->OptionalHeader.DataDirectory[ IMAGE_DIRECTORY_ENTRY_EXPORT ].Size;

    AddressOfNames        = RVA2VA( PVOID, DllModuleBase, ModuleExportedDirectory->AddressOfNames );
    AddressOfFunctions    = RVA2VA( PVOID, DllModuleBase, ModuleExportedDirectory->AddressOfFunctions );
    AddressOfNameOrdinals = RVA2VA( PVOID, DllModuleBase, ModuleExportedDirectory->AddressOfNameOrdinals );

    for ( DWORD i = 0; i < ModuleExportedDirectory->NumberOfNames; i++ )
    {
        if ( KHashString( RVA2VA( PCHAR, DllModuleBase, AddressOfNames[ i ] ), 0 ) == FunctionHash )
        {
            FunctionAddr = RVA2VA( PVOID, DllModuleBase, AddressOfFunctions[ AddressOfNameOrdinals[ i ] ] );
            if ( ( ULONG_PTR ) FunctionAddr >= ( ULONG_PTR ) ModuleExportedDirectory &&
                 ( ULONG_PTR ) FunctionAddr < RVA2VA( ULONG_PTR, ModuleExportedDirectory, ExportedDirectorySize ) )
            {
                CHAR Library[ MAX_PATH ]  = { 0 };
                CHAR Function[ MAX_PATH ] = { 0 };

                Index = CopyDotStr( FunctionAddr );
                Memcpy( Library, FunctionAddr, Index );
                Memcpy( Function, RVA2VA( PVOID, FunctionAddr, Index + 1 ), KStringLengthA( RVA2VA( PCHAR, FunctionAddr, Index + 1 ) ) );

                DllModuleBase = KLoadLibrary( Instance, Library );
                FunctionAddr  = KGetProcAddressByHash( Instance, DllModuleBase, KHashString( Function, 0 ), 0 );
            }

            return FunctionAddr;
        }
    }

    return NULL;
}

VOID KResolveIAT( PINSTANCE Instance, LPVOID KaynImage, LPVOID IatDir )
{
    PIMAGE_THUNK_DATA        OriginalTD        = NULL;
    PIMAGE_THUNK_DATA        FirstTD           = NULL;
    PIMAGE_IMPORT_DESCRIPTOR pImportDescriptor = NULL;
    PIMAGE_IMPORT_BY_NAME    pImportByName     = NULL;
    PCHAR                    ImportModuleName  = NULL;
    HMODULE                  ImportModule      = NULL;

    for ( pImportDescriptor = IatDir; pImportDescriptor->Name != 0; ++pImportDescriptor )
    {
        ImportModuleName = RVA2VA( PCHAR, KaynImage, pImportDescriptor->Name );
        ImportModule     = KLoadLibrary( Instance, ImportModuleName );

        OriginalTD = RVA2VA( PIMAGE_THUNK_DATA, KaynImage, pImportDescriptor->OriginalFirstThunk );
        FirstTD    = RVA2VA( PIMAGE_THUNK_DATA, KaynImage, pImportDescriptor->FirstThunk );

        for ( ; OriginalTD->u1.AddressOfData != 0 ; ++OriginalTD, ++FirstTD )
        {
            if ( IMAGE_SNAP_BY_ORDINAL( OriginalTD->u1.Ordinal ) )
            {
                PVOID Function = KGetProcAddressByHash( Instance, ImportModule, 0, IMAGE_ORDINAL( OriginalTD->u1.Ordinal ) );
                if ( Function != NULL )
                    FirstTD->u1.Function = ( ULONGLONG ) ( ULONG_PTR ) Function;
            }
            else
            {
                pImportByName       = RVA2VA( PIMAGE_IMPORT_BY_NAME, KaynImage, OriginalTD->u1.AddressOfData );
                DWORD  FunctionHash = KHashString( pImportByName->Name, KStringLengthA( pImportByName->Name ) );
                LPVOID Function     = KGetProcAddressByHash( Instance, ImportModule, FunctionHash, 0 );

                if ( Function != NULL )
                    FirstTD->u1.Function = ( ULONGLONG ) ( ULONG_PTR ) Function;
            }
        }
    }
}

VOID KReAllocSections( PVOID KaynImage, PVOID ImageBase, PVOID BaseRelocDir )
{
    PIMAGE_BASE_RELOCATION pImageBR = ( PIMAGE_BASE_RELOCATION ) BaseRelocDir;
    LPVOID                 OffsetIB = C_PTR( U_PTR( KaynImage ) - U_PTR( ImageBase ) );
    PIMAGE_RELOC           Reloc    = NULL;

    while ( pImageBR->VirtualAddress != 0 )
    {
        Reloc = ( PIMAGE_RELOC ) ( pImageBR + 1 );

        while ( ( PBYTE ) Reloc != ( PBYTE ) pImageBR + pImageBR->SizeOfBlock )
        {
            if ( Reloc->type == IMAGE_REL_TYPE )
                *( ULONG_PTR * ) ( U_PTR( KaynImage ) + pImageBR->VirtualAddress + Reloc->offset ) += ( ULONG_PTR ) OffsetIB;
            else if ( Reloc->type != IMAGE_REL_BASED_ABSOLUTE )
                __debugbreak();

            Reloc++;
        }

        pImageBR = ( PIMAGE_BASE_RELOCATION ) Reloc;
    }
}

PVOID KLoadLibrary( PINSTANCE Instance, LPSTR ModuleName )
{
    UNICODE_STRING  UnicodeString           = { 0 };
    WCHAR           ModuleNameW[ MAX_PATH ] = { 0 };
    DWORD           dwModuleNameSize        = ( DWORD ) KStringLengthA( ModuleName );
    HMODULE         Module                  = NULL;

    if ( ! ModuleName )
        return NULL;

    KCharStringToWCharString( ModuleNameW, ModuleName, dwModuleNameSize );

    if ( ModuleNameW )
    {
        USHORT DestSize             = ( USHORT ) ( KStringLengthW( ModuleNameW ) * sizeof( WCHAR ) );
        UnicodeString.Length        = DestSize;
        UnicodeString.MaximumLength = DestSize + sizeof( WCHAR );
    }

    UnicodeString.Buffer = ModuleNameW;

    if ( NT_SUCCESS( Instance->Win32.LdrLoadDll( NULL, 0, &UnicodeString, ( PVOID * ) &Module ) ) )
        return Module;

    return NULL;
}

DWORD KHashString( PVOID String, SIZE_T Length )
{
    return MugenHashString( String, Length );
}

SIZE_T KStringLengthA( LPCSTR String )
{
    LPCSTR String2;
    for ( String2 = String; *String2; ++String2 )
        ;
    return ( SIZE_T ) ( String2 - String );
}

SIZE_T KStringLengthW( LPCWSTR String )
{
    LPCWSTR String2;
    for ( String2 = String; *String2; ++String2 )
        ;
    return ( SIZE_T ) ( String2 - String );
}

SIZE_T KCharStringToWCharString( PWCHAR Destination, PCHAR Source, SIZE_T MaximumAllowed )
{
    INT Length = ( INT ) MaximumAllowed;

    while ( --Length >= 0 )
    {
        if ( !( *Destination++ = *Source++ ) )
            return MaximumAllowed - ( SIZE_T ) Length - 1;
    }

    return MaximumAllowed - ( SIZE_T ) Length;
}