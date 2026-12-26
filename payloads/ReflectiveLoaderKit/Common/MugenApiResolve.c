/* Unified PEB module walk + export hash (stage-0 + inject).
 * MugenHashString mirrors Demon HashEx (byte walk of UNICODE_STRING buffer); see builder/hashgen.go hashExWide. */
#include <MugenApiResolve.h>

#ifdef MUGEN_STAGE0_BUILD
#include <Macro.h>
#include <Native.h>
#define MUGEN_LOADER_SEC SEC( text, B )
#else
#include <windows.h>
#include <Macro.h>
#include <Native.h>
#define MUGEN_LOADER_SEC
#endif

#ifndef HASH_KEY
#define HASH_KEY MUGEN_HASH_KEY
#endif

MUGEN_LOADER_SEC DWORD MugenHashString( PVOID String, SIZE_T Length )
{
    ULONG   Hash = HASH_KEY;
    PUCHAR  Ptr  = String;

    do
    {
        UCHAR character = *Ptr;

        if ( ! Length )
        {
            if ( !*Ptr )
                break;
        }
        else
        {
            if ( ( ULONG ) ( Ptr - ( PUCHAR ) String ) >= Length )
                break;
            if ( !*Ptr )
                ++Ptr;
        }

        if ( character >= 'a' )
            character -= 0x20;

        Hash = ( ( Hash << 5 ) + Hash ) + character;
        ++Ptr;
    } while ( TRUE );

    return Hash;
}

MUGEN_LOADER_SEC PVOID MugenModuleByHash( DWORD ModuleHash )
{
    PLDR_DATA_TABLE_ENTRY LoaderEntry = NULL;
    PLIST_ENTRY           ModuleList  = NULL;
    PLIST_ENTRY           NextList    = NULL;

    ModuleList = & ( ( PPEB ) PPEB_PTR )->Ldr->InLoadOrderModuleList;
    NextList   = ModuleList->Flink;

    for ( ; ModuleList != NextList ; NextList = NextList->Flink )
    {
        LoaderEntry = ( PLDR_DATA_TABLE_ENTRY ) NextList;

        if ( MugenHashString( LoaderEntry->BaseDllName.Buffer, LoaderEntry->BaseDllName.Length ) == ModuleHash )
            return LoaderEntry->DllBase;
    }

    return NULL;
}

MUGEN_LOADER_SEC PVOID MugenExportByHash( PVOID Module, DWORD FunctionHash )
{
    PIMAGE_NT_HEADERS       ModuleNtHeader          = NULL;
    PIMAGE_EXPORT_DIRECTORY ModuleExportedDirectory = NULL;
    PDWORD                  AddressOfFunctions      = NULL;
    PDWORD                  AddressOfNames          = NULL;
    PWORD                   AddressOfNameOrdinals   = NULL;
    PUCHAR                  ModuleBase              = Module;

    if ( ! Module || ! FunctionHash )
        return NULL;

    ModuleNtHeader          = ( PIMAGE_NT_HEADERS ) ( ModuleBase + ( ( PIMAGE_DOS_HEADER ) ModuleBase )->e_lfanew );
    ModuleExportedDirectory = ( PIMAGE_EXPORT_DIRECTORY ) ( ModuleBase + ModuleNtHeader->OptionalHeader.DataDirectory[ IMAGE_DIRECTORY_ENTRY_EXPORT ].VirtualAddress );

    AddressOfNames        = ( PDWORD ) ( ModuleBase + ModuleExportedDirectory->AddressOfNames );
    AddressOfFunctions    = ( PDWORD ) ( ModuleBase + ModuleExportedDirectory->AddressOfFunctions );
    AddressOfNameOrdinals = ( PWORD ) ( ModuleBase + ModuleExportedDirectory->AddressOfNameOrdinals );

    for ( DWORD i = 0; i < ModuleExportedDirectory->NumberOfNames; i++ )
    {
        if ( MugenHashString( ( PVOID ) ( ModuleBase + AddressOfNames[ i ] ), 0 ) == FunctionHash )
            return ( PVOID ) ( ModuleBase + AddressOfFunctions[ AddressOfNameOrdinals[ i ] ] );
    }

    return NULL;
}