#include <crypt/Chacha20.h>

static UINT32 Rotl32( UINT32 x, INT n ) {
    return ( x << n ) | ( x >> ( 32 - n ) );
}

#define QR( a, b, c, d ) do { \
    (a) += (b); (d) ^= (a); (d) = Rotl32( (d), 16 ); \
    (c) += (d); (b) ^= (c); (b) = Rotl32( (b), 12 ); \
    (a) += (b); (d) ^= (a); (d) = Rotl32( (d),  8 ); \
    (c) += (d); (b) ^= (c); (b) = Rotl32( (b),  7 ); \
} while(0)

static UINT32 LoadLe32( const PUINT8 p ) {
    return (UINT32)p[0]
         | ( (UINT32)p[1] <<  8 )
         | ( (UINT32)p[2] << 16 )
         | ( (UINT32)p[3] << 24 );
}

static VOID Chacha20Block( PUINT32 out, const PUINT32 st ) {
    UINT32 x[16];
    INT    i;
    for ( i = 0; i < 16; i++ ) x[i] = st[i];
    for ( i = 0; i < 10; i++ ) {
        QR( x[0], x[4], x[8],  x[12] );
        QR( x[1], x[5], x[9],  x[13] );
        QR( x[2], x[6], x[10], x[14] );
        QR( x[3], x[7], x[11], x[15] );
        QR( x[0], x[5], x[10], x[15] );
        QR( x[1], x[6], x[11], x[12] );
        QR( x[2], x[7], x[8],  x[13] );
        QR( x[3], x[4], x[9],  x[14] );
    }
    for ( i = 0; i < 16; i++ ) out[i] = x[i] + st[i];
}

void Chacha20XCrypt( const PUINT8 key32, const PUINT8 nonce12, UINT32 counter,
                     PUINT8 buf, SIZE_T length )
{
    UINT32 st[16] = {
        0x61707865u, 0x3320646eu, 0x79622d32u, 0x6b206574u,
        LoadLe32( key32 ),      LoadLe32( key32 +  4 ),
        LoadLe32( key32 +  8 ), LoadLe32( key32 + 12 ),
        LoadLe32( key32 + 16 ), LoadLe32( key32 + 20 ),
        LoadLe32( key32 + 24 ), LoadLe32( key32 + 28 ),
        counter,
        LoadLe32( nonce12 ),    LoadLe32( nonce12 + 4 ), LoadLe32( nonce12 + 8 )
    };
    UINT32 block[16];
    SIZE_T i = 0;

    while ( i < length ) {
        Chacha20Block( block, st );
        st[12]++;
        const PUINT8 kb = (PUINT8) block;
        SIZE_T       j;
        for ( j = 0; j < 64 && i < length; j++, i++ )
            buf[i] ^= kb[j];
    }
}