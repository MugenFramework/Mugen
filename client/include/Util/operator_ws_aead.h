#ifndef OPERATOR_WS_AEAD_H
#define OPERATOR_WS_AEAD_H

#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

int operator_ws_seal(const uint8_t key[32], uint64_t* send_seq,
    const uint8_t* plain, size_t plain_len, uint8_t** out, size_t* out_len);

int operator_ws_open(const uint8_t key[32], uint64_t* recv_seq,
    const uint8_t* frame, size_t frame_len, uint8_t** plain, size_t* plain_len);

#ifdef __cplusplus
}
#endif

#endif