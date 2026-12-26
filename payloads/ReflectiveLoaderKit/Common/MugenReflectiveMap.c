#include <MugenReflectiveMap.h>
#include <MugenProtectSections.h>
#include <Native.h>
#include <ntdef.h>

VOID MugenReflectiveMapDll( PINSTANCE Instance, HMODULE KaynLibraryLdr, LPVOID lpParameter )
{
    PIMAGE_NT_HEADERS       NtHeaders       = NULL;
    PIMAGE_SECTION_HEADER   SecHeader       = NULL;
    LPVOID                  KVirtualMemory  = NULL;
    SIZE_T                  KMemSize        = 0;
    PVOID                   SecMemory       = NULL;
    SIZE_T                  SecMemorySize   = 0;
    ULONG                   Protection      = 0;
    ULONG                   OldProtection   = 0;
    PIMAGE_DATA_DIRECTORY   ImageDir        = NULL;
    DWORD                   rva             = 0;
    PIMAGE_TLS_DIRECTORY    tls             = 0;
    PIMAGE_TLS_CALLBACK     *callbacks      = NULL;

    NtHeaders = RVA2VA( PIMAGE_NT_HEADERS, KaynLibraryLdr, ( ( PIMAGE_DOS_HEADER ) KaynLibraryLdr )->e_lfanew );
    KMemSize  = NtHeaders->OptionalHeader.SizeOfImage;

    if ( ! NT_SUCCESS( Instance->Win32.NtAllocateVirtualMemory( NtCurrentProcess(), &KVirtualMemory, 0, &KMemSize, MEM_COMMIT, PAGE_READWRITE ) ) )
        return;

    Memcpy( KVirtualMemory, KaynLibraryLdr, NtHeaders->OptionalHeader.SizeOfHeaders );
    ( ( PIMAGE_NT_HEADERS ) KVirtualMemory )->OptionalHeader.ImageBase = KVirtualMemory;

    SecHeader = IMAGE_FIRST_SECTION( NtHeaders );
    for ( DWORD i = 0; i < NtHeaders->FileHeader.NumberOfSections; i++ )
    {
        Memcpy(
            RVA2VA( PVOID, KVirtualMemory, SecHeader[ i ].VirtualAddress ),
            RVA2VA( PVOID, KaynLibraryLdr, SecHeader[ i ].PointerToRawData ),
            SecHeader[ i ].SizeOfRawData
        );
    }

    ImageDir = & NtHeaders->OptionalHeader.DataDirectory[ IMAGE_DIRECTORY_ENTRY_IMPORT ];
    if ( ImageDir->VirtualAddress )
        KResolveIAT( Instance, KVirtualMemory, RVA2VA( PVOID, KVirtualMemory, ImageDir->VirtualAddress ) );

    ImageDir = & NtHeaders->OptionalHeader.DataDirectory[ IMAGE_DIRECTORY_ENTRY_BASERELOC ];
    if ( ImageDir->VirtualAddress )
        KReAllocSections( KVirtualMemory, NtHeaders->OptionalHeader.ImageBase, RVA2VA( PVOID, KVirtualMemory, ImageDir->VirtualAddress ) );

    SecMemory     = KVirtualMemory;
    SecMemorySize = NtHeaders->OptionalHeader.SizeOfHeaders;
    Protection    = PAGE_READONLY;
    OldProtection = 0;
    Instance->Win32.NtProtectVirtualMemory( NtCurrentProcess(), &SecMemory, &SecMemorySize, Protection, &OldProtection );

    MugenProtectMappedSections(
        Instance->Win32.NtProtectVirtualMemory,
        KVirtualMemory,
        SecHeader,
        NtHeaders->FileHeader.NumberOfSections,
        0,
        NULL
    );

    Instance->Win32.NtFlushInstructionCache( NtCurrentProcess(), NULL, 0 );

    rva = NtHeaders->OptionalHeader.DataDirectory[ IMAGE_DIRECTORY_ENTRY_TLS ].VirtualAddress;
    if ( rva != 0 )
    {
        tls       = RVA2VA( PIMAGE_TLS_DIRECTORY, KVirtualMemory, rva );
        callbacks = ( PIMAGE_TLS_CALLBACK * ) tls->AddressOfCallBacks;

        if ( callbacks )
        {
            while ( *callbacks != NULL )
            {
                ( *callbacks )( ( LPVOID ) KVirtualMemory, DLL_PROCESS_ATTACH, NULL );
                callbacks++;
            }
        }
    }

    BOOL ( WINAPI * DllMain )( PVOID, DWORD, PVOID ) = RVA2VA( PVOID, KVirtualMemory, NtHeaders->OptionalHeader.AddressOfEntryPoint );
    DllMain( KVirtualMemory, DLL_PROCESS_ATTACH, lpParameter );
}