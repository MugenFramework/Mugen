#ifndef DEMON_AEAD_V2_H
#define DEMON_AEAD_V2_H

#include <windows.h>

#define DEMON_FRAME_AEAD_V2 0x02u

extern UINT64 DemonAeadSendSeq;
extern UINT64 DemonAeadRecvSeq;
extern BOOL   DemonUseAead;

BOOL DemonAeadV2Seal(
    _In_  PBYTE   plain,
    _In_  SIZE_T  plainLen,
    _Out_ PBYTE*  frame,
    _Out_ PSIZE_T frameLen
);

BOOL DemonAeadV2Open(
    _In_  PBYTE   frame,
    _In_  SIZE_T  frameLen,
    _Out_ PBYTE*  plain,
    _Out_ PSIZE_T plainLen
);

#endif