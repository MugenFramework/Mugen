#include <crypt/DemonAeadV2.h>
#include <crypt/monocypher.h>

#include <Demon.h>
#include <core/MiniStd.h>
#include <core/Win32.h>

#define DEMON_AEAD_HDR_LEN   9u
#define DEMON_AEAD_NONCE_LEN 12u
#define DEMON_AEAD_TAG_LEN   16u

UINT64 DemonAeadSendSeq = 0;
UINT64 DemonAeadRecvSeq = 0;
BOOL   DemonUseAead     = FALSE;

static VOID WriteBE64( PUCHAR out, UINT64 v )
{
    for ( INT i = 7; i >= 0; i-- )
    {
        out[ i ] = ( UCHAR )( v & 0xFF );
        v >>= 8;
    }
}

static UINT64 ReadBE64( PUCHAR in )
{
    UINT64 v = 0;
    for ( INT i = 0; i < 8; i++ )
    {
        v = ( v << 8 ) | in[ i ];
    }
    return v;
}

BOOL DemonAeadV2Seal(
    _In_  PBYTE   plain,
    _In_  SIZE_T  plainLen,
    _Out_ PBYTE*  frame,
    _Out_ PSIZE_T frameLen
) {
    SIZE_T   total  = 0;
    PBYTE    out    = NULL;
    PBYTE    ct     = NULL;
    UINT64   seq    = 0;

    if ( !plain || !frame || !frameLen || !Instance || !Instance->Config.AES.Key )
        return FALSE;

    total = DEMON_AEAD_HDR_LEN + DEMON_AEAD_NONCE_LEN + plainLen + DEMON_AEAD_TAG_LEN;
    out = Instance->Win32.LocalAlloc( LPTR, total );
    if ( !out )
        return FALSE;

    DemonAeadSendSeq++;
    seq = DemonAeadSendSeq;

    out[ 0 ] = DEMON_FRAME_AEAD_V2;
    WriteBE64( out + 1, seq );

    for ( SIZE_T i = 0; i < DEMON_AEAD_NONCE_LEN; i++ )
    {
        out[ DEMON_AEAD_HDR_LEN + i ] = ( UCHAR )( RandomNumber32() & 0xFF );
    }

    ct = out + DEMON_AEAD_HDR_LEN + DEMON_AEAD_NONCE_LEN;
    {
        crypto_aead_ctx ctx   = { 0 };
        UCHAR           mac[ DEMON_AEAD_TAG_LEN ] = { 0 };

        crypto_aead_init_ietf( &ctx, Instance->Config.AES.Key, out + DEMON_AEAD_HDR_LEN );
        crypto_aead_write( &ctx, ct, mac, out, DEMON_AEAD_HDR_LEN, plain, plainLen );
        MemCopy( ct + plainLen, mac, DEMON_AEAD_TAG_LEN );
    }

    *frame    = out;
    *frameLen = total;
    DemonUseAead = TRUE;
    return TRUE;
}

BOOL DemonAeadV2Open(
    _In_  PBYTE   frame,
    _In_  SIZE_T  frameLen,
    _Out_ PBYTE*  plain,
    _Out_ PSIZE_T plainLen
) {
    UINT64 seq     = 0;
    SIZE_T msgLen  = 0;
    SIZE_T boxLen  = 0;
    SIZE_T ctLen   = 0;
    PBYTE  box     = NULL;
    PBYTE  msg     = NULL;
    PBYTE  nonce   = NULL;

    if ( !frame || !plain || !plainLen || frameLen < DEMON_AEAD_HDR_LEN + DEMON_AEAD_NONCE_LEN + DEMON_AEAD_TAG_LEN )
        return FALSE;
    if ( frame[ 0 ] != DEMON_FRAME_AEAD_V2 || !Instance || !Instance->Config.AES.Key )
        return FALSE;

    seq = ReadBE64( frame + 1 );
    if ( seq <= DemonAeadRecvSeq )
        return FALSE;

    nonce  = frame + DEMON_AEAD_HDR_LEN;
    box    = frame + DEMON_AEAD_HDR_LEN + DEMON_AEAD_NONCE_LEN;
    boxLen = frameLen - ( DEMON_AEAD_HDR_LEN + DEMON_AEAD_NONCE_LEN );
    if ( boxLen < DEMON_AEAD_TAG_LEN )
        return FALSE;

    ctLen  = boxLen - DEMON_AEAD_TAG_LEN;
    msgLen = ctLen;

    msg = Instance->Win32.LocalAlloc( LPTR, msgLen ? msgLen : 1 );
    if ( !msg )
        return FALSE;

    {
        crypto_aead_ctx ctx   = { 0 };
        UCHAR           mac[ DEMON_AEAD_TAG_LEN ] = { 0 };

        MemCopy( mac, box + ctLen, DEMON_AEAD_TAG_LEN );
        crypto_aead_init_ietf( &ctx, Instance->Config.AES.Key, nonce );
        if ( crypto_aead_read( &ctx, msg, mac, frame, DEMON_AEAD_HDR_LEN, box, ctLen ) != 0 )
        {
            Instance->Win32.LocalFree( msg );
            return FALSE;
        }
    }

    DemonAeadRecvSeq = seq;
    DemonUseAead     = TRUE;
    *plain           = msg;
    *plainLen        = msgLen;
    return TRUE;
}