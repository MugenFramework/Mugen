#ifndef CHACHA20_H
#define CHACHA20_H

#include <windows.h>

/* RFC 8439 ChaCha20 stream; counter starts at 0. */
void Chacha20XCrypt( const PUINT8 key32, const PUINT8 nonce12, UINT32 counter,
                     PUINT8 buf, SIZE_T length );

#endif