#include <windows.h>

DWORD WINAPI DotnetHostThread( LPVOID Parameter );

BOOL WINAPI DllMain( HINSTANCE hInst, DWORD Reason, LPVOID Reserved )
{
    HANDLE hThread = NULL;

    if ( Reason == DLL_PROCESS_ATTACH )
    {
        DisableThreadLibraryCalls( hInst );
        hThread = CreateThread( NULL, 0, DotnetHostThread, Reserved, 0, NULL );
        if ( hThread )
            CloseHandle( hThread );
    }

    return TRUE;
}