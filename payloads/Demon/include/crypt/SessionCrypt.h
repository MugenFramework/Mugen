#ifndef SESSION_CRYPT_H
#define SESSION_CRYPT_H

#include <windows.h>

/* Application-layer session crypto (AES-CTR legacy or ChaCha20). */
VOID SessionXCryptBuffer( PUINT8 buf, SIZE_T length, PBYTE key, PBYTE iv );

#endif