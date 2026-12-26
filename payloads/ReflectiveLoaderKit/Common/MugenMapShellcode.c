#include <MugenMapShellcode.h>
#include <Macro.h>
#include <MugenProtectSections.h>
#include <MugenRelocShellcode.h>
#include <ntdef.h>

#define PAGE_SIZE 4096

VOID MugenMapAttachedDllStage0( PINSTANCE Instance, HMODULE KaynLibraryLdr )
{
    PIMAGE_NT_HEADERS     NtHeaders      = NULL;
    PIMAGE_SECTION_HEADER SecHeader      = NULL;
    LPVOID                KVirtualMemory = NULL;
    SIZE_T                KMemSize       = 0;
    DWORD                 KHdrSize       = 0;
    PIMAGE_DATA_DIRECTORY ImageDir       = NULL;
    KAYN_ARGS             KaynArgs       = { 0 };
    MUGEN_TEXT_SPAN       TextSpan       = { 0 };

    NtHeaders = ( PIMAGE_NT_HEADERS ) ( ( ULONG_PTR ) KaynLibraryLdr + ( ( PIMAGE_DOS_HEADER ) KaynLibraryLdr )->e_lfanew );
    SecHeader = IMAGE_FIRST_SECTION( NtHeaders );
    KHdrSize  = SecHeader[ 0 ].VirtualAddress;
    KMemSize  = NtHeaders->OptionalHeader.SizeOfImage - KHdrSize;

    if ( ! NT_SUCCESS( Instance->Win32.NtAllocateVirtualMemory( NtCurrentProcess(), &KVirtualMemory, 0, &KMemSize, MEM_COMMIT, PAGE_READWRITE ) ) )
        return;

    KaynArgs.KaynLdr   = ( PVOID ) ( ( ( ULONG_PTR ) KaynLibraryLdr ) & ( ~( PAGE_SIZE - 1 ) ) );
    KaynArgs.DllCopy   = KaynLibraryLdr;
    KaynArgs.Demon     = KVirtualMemory;
    KaynArgs.DemonSize = ( DWORD ) KMemSize;

    for ( DWORD i = 0; i < NtHeaders->FileHeader.NumberOfSections; i++ )
    {
        __builtin_memcpy(
            ( PVOID ) ( ( ULONG_PTR ) KVirtualMemory + SecHeader[ i ].VirtualAddress - KHdrSize ),
            ( PVOID ) ( ( ULONG_PTR ) KaynLibraryLdr + SecHeader[ i ].PointerToRawData ),
            SecHeader[ i ].SizeOfRawData
        );
    }

    ImageDir = & NtHeaders->OptionalHeader.DataDirectory[ IMAGE_DIRECTORY_ENTRY_BASERELOC ];
    if ( ImageDir->VirtualAddress )
    {
        MugenRelocHeaderBias(
            KVirtualMemory,
            ( PVOID ) ( ULONG_PTR ) NtHeaders->OptionalHeader.ImageBase,
            ( PVOID ) ( ( ULONG_PTR ) KVirtualMemory + ImageDir->VirtualAddress ),
            KHdrSize
        );
    }

    MugenProtectMappedSections(
        Instance->Win32.NtProtectVirtualMemory,
        KVirtualMemory,
        SecHeader,
        NtHeaders->FileHeader.NumberOfSections,
        KHdrSize,
        &TextSpan
    );

    KaynArgs.TxtBase = TextSpan.TxtBase;
    KaynArgs.TxtSize = TextSpan.TxtSize;

    BOOL ( WINAPI * DllMain )( PVOID, DWORD, PVOID ) = ( PVOID ) ( ( ULONG_PTR ) KVirtualMemory + NtHeaders->OptionalHeader.AddressOfEntryPoint - KHdrSize );
    DllMain( KVirtualMemory, DLL_PROCESS_ATTACH, &KaynArgs );
}