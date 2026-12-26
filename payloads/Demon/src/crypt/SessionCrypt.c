#include <crypt/SessionCrypt.h>

#if defined( DEMON_USE_CHACHA20 ) && ( DEMON_USE_CHACHA20 == 1 )
#include <crypt/Chacha20.h>
#else
#define CTR    1
#define AES256 1
#include <crypt/AesCrypt.h>
#endif

VOID SessionXCryptBuffer( PUINT8 buf, SIZE_T length, PBYTE key, PBYTE iv )
{
    if ( !buf || !length || !key || !iv )
        return;

#if defined( DEMON_USE_CHACHA20 ) && ( DEMON_USE_CHACHA20 == 1 )
    Chacha20XCrypt( key, iv, 0, buf, length );
#else
    AESCTX AesCtx = { 0 };
    AesInit( &AesCtx, key, iv );
    AesXCryptBuffer( &AesCtx, buf, length );
#endif
}