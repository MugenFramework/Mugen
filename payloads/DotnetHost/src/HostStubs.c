#ifdef DOTNET_HOST

#include <Demon.h>
#include <core/Package.h>
#include <core/SysNative.h>
#include <core/Memory.h>
#include <core/HwBpExceptions.h>
#include <core/HwBpEngine.h>

PPACKAGE PackageCreate( UINT32 CommandID ) { (void)CommandID; return NULL; }
PPACKAGE PackageCreateWithRequestID( UINT32 CommandID, UINT32 RequestID )
{
    (void)CommandID;
    (void)RequestID;
    return NULL;
}
VOID PackageAddInt32( PPACKAGE package, UINT32 data ) { (void)package; (void)data; }
VOID PackageAddBytes( PPACKAGE package, PBYTE data, SIZE_T dataSize )
{
    (void)package;
    (void)data;
    (void)dataSize;
}
VOID PackageTransmit( PPACKAGE package ) { (void)package; }
VOID PackageTransmitError( UINT32 type, UINT32 error ) { (void)type; (void)error; }

NTSTATUS NTAPI SysNtClose( HANDLE Handle )
{
    if ( Instance && Instance->Win32.NtClose )
        return Instance->Win32.NtClose( Handle );
    return STATUS_UNSUCCESSFUL;
}

VOID PackageAddPtr( PPACKAGE package, PVOID data ) { (void)package; (void)data; }

PVOID MmHeapAlloc( ULONG Length )
{
    if ( Instance && Instance->Win32.LocalAlloc )
        return Instance->Win32.LocalAlloc( LPTR, Length );
    return NULL;
}

BOOL MmHeapFree( PVOID Memory )
{
    if ( Memory && Instance && Instance->Win32.LocalFree ) {
        Instance->Win32.LocalFree( Memory );
        return TRUE;
    }
    return FALSE;
}

NTSTATUS HwBpEngineInit( PHWBP_ENGINE Engine, PVOID GlobalVeh )
{
    (void)Engine;
    (void)GlobalVeh;
    return STATUS_SUCCESS;
}

NTSTATUS HwBpEngineDestroy( PHWBP_ENGINE Engine )
{
    (void)Engine;
    return STATUS_SUCCESS;
}

NTSTATUS HwBpEngineAdd( PHWBP_ENGINE Engine, DWORD Tid, PVOID Address, PVOID Callback, BYTE Position )
{
    (void)Engine;
    (void)Tid;
    (void)Address;
    (void)Callback;
    (void)Position;
    return STATUS_SUCCESS;
}

VOID HwBpExAmsiScanBuffer( PEXCEPTION_POINTERS Exception ) { (void)Exception; }
VOID HwBpExNtTraceEvent( PEXCEPTION_POINTERS Exception ) { (void)Exception; }

NTSTATUS SysNtTerminateThread( HANDLE h, NTSTATUS s ) { (void)h; (void)s; return STATUS_SUCCESS; }

#endif