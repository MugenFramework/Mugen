#include <Demon.h>

#include <crypt/DemonInitWire.h>
#include <crypt/Chacha20.h>
#include <core/MiniStd.h>
#include <core/Package.h>
#include <core/Win32.h>

#ifdef DEMON_INIT_PSK
static const UINT8 g_demon_init_psk[32] = DEMON_INIT_PSK_BYTES;
#endif

BOOL DemonSealInitWirePSK( PPACKAGE Package )
{
#ifdef DEMON_INIT_PSK
    const UINT32 httpHdr = sizeof( UINT32 ) * 3;
    UINT8      nonce[12];
    UINT8      mark = DEMON_INIT_WIRE_ENC;
    SIZE_T     plainLen;
    PBYTE      plain;
    PBYTE      frame;
    SIZE_T     frameLen;
    PBYTE      newBuf;

    if ( !Package || !Package->Buffer || Package->Length <= httpHdr )
        return FALSE;

    plainLen = Package->Length - httpHdr;
    plain    = Package->Buffer + httpHdr;

    frameLen = 1 + 12 + plainLen;
    frame    = Instance->Win32.LocalAlloc( LPTR, frameLen );
    if ( !frame )
        return FALSE;

    frame[0] = mark;
    for ( SIZE_T i = 0; i < 12; i++ )
        nonce[i] = ( UINT8 )( RandomNumber32() & 0xFF );
    MemCopy( frame + 1, nonce, 12 );
    MemCopy( frame + 13, plain, plainLen );
    Chacha20XCrypt( g_demon_init_psk, nonce, 0, frame + 13, plainLen );

    newBuf = Instance->Win32.LocalAlloc( LPTR, httpHdr + frameLen );
    if ( !newBuf ) {
        Instance->Win32.LocalFree( frame );
        return FALSE;
    }
    MemCopy( newBuf, Package->Buffer, httpHdr );
    MemCopy( newBuf + httpHdr, frame, frameLen );
    Instance->Win32.LocalFree( frame );

    Instance->Win32.LocalFree( Package->Buffer );
    Package->Buffer = newBuf;
    Package->Length = httpHdr + frameLen;
    Int32ToBuffer( Package->Buffer, ( UINT32 )( Package->Length - sizeof( UINT32 ) ) );
    return TRUE;
#else
    (void)Package;
    return TRUE;
#endif
}