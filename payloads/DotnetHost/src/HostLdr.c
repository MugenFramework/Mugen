/* PE/module helpers for DotnetHost (from Demon Win32.c, trimmed). */
#include <Demon.h>
#include <core/MiniStd.h>
#include <core/Win32.h>

ULONG HashEx( PVOID String, ULONG Length, BOOL Upper )
{
    ULONG  Hash = HASH_KEY;
    PUCHAR Ptr  = String;

    if ( ! String )
        return 0;

    do {
        UCHAR character = *Ptr;

        if ( ! Length ) {
            if ( ! *Ptr )
                break;
        } else {
            if ( ( ULONG )( C_PTR( Ptr ) - String ) >= Length )
                break;
            if ( !*Ptr )
                ++Ptr;
        }

        if ( Upper && character >= 'a' )
            character -= 0x20;

        Hash = ( ( Hash << 5 ) + Hash ) + character;
        ++Ptr;
    } while ( TRUE );

    return Hash;
}

PVOID LdrModulePeb( DWORD Hash )
{
    PLDR_DATA_TABLE_ENTRY Ldr = NULL;
    PLIST_ENTRY           Hdr = NULL;
    PLIST_ENTRY           Ent = NULL;
    PPEB                  Peb = NULL;

    if ( ! Instance->Teb )
        Instance->Teb = NtCurrentTeb();

    Peb = Instance->Teb->ProcessEnvironmentBlock;
    Hdr = &Peb->Ldr->InLoadOrderModuleList;
    Ent = Hdr->Flink;

    for ( ; Hdr != Ent ; Ent = Ent->Flink ) {
        Ldr = C_PTR( Ent );
        if ( HashEx( Ldr->BaseDllName.Buffer, Ldr->BaseDllName.Length, TRUE ) == Hash || Hash == 0 )
            return Ldr->DllBase;
    }

    return NULL;
}

PVOID LdrFunctionAddr( PVOID Module, DWORD Hash )
{
    PIMAGE_NT_HEADERS       NtHeader     = NULL;
    PIMAGE_EXPORT_DIRECTORY ExpDirectory = NULL;
    PDWORD                  AddrOfFunctions = NULL;
    PDWORD                  AddrOfNames  = NULL;
    PWORD                   AddrOfOrdinals = NULL;
    PVOID                   FunctionAddr = NULL;
    PCHAR                   FunctionName = NULL;

    if ( ! Module || ! Hash )
        return NULL;

    NtHeader         = C_PTR( Module + ( ( PIMAGE_DOS_HEADER ) Module )->e_lfanew );
    ExpDirectory     = C_PTR( Module + NtHeader->OptionalHeader.DataDirectory[ IMAGE_DIRECTORY_ENTRY_EXPORT ].VirtualAddress );
    AddrOfNames      = C_PTR( Module + ExpDirectory->AddressOfNames );
    AddrOfFunctions  = C_PTR( Module + ExpDirectory->AddressOfFunctions );
    AddrOfOrdinals   = C_PTR( Module + ExpDirectory->AddressOfNameOrdinals );

    for ( DWORD i = 0; i < ExpDirectory->NumberOfNames; i++ ) {
        FunctionName = ( PCHAR ) Module + AddrOfNames[ i ];
        if ( HashEx( FunctionName, 0, TRUE ) == Hash ) {
            FunctionAddr = C_PTR( Module + AddrOfFunctions[ AddrOfOrdinals[ i ] ] );
            return FunctionAddr;
        }
    }

    return NULL;
}

PVOID LdrModuleLoad( LPSTR ModuleName )
{
    WCHAR NameW[ 260 ] = { 0 };

    if ( ! ModuleName || ! Instance->Win32.LoadLibraryW )
        return NULL;

    CharStringToWCharString( NameW, ModuleName, StringLengthA( ModuleName ) );
    return Instance->Win32.LoadLibraryW( NameW );
}