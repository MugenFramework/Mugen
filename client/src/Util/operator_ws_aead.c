#include <Util/operator_ws_aead.h>

#include <crypt/monocypher.h>
#include <stdlib.h>
#include <string.h>
#include <stdint.h>

#define WS_AEAD_HDR_LEN   9u
#define WS_AEAD_NONCE_LEN 12u
#define WS_AEAD_TAG_LEN   16u
#define WS_FRAME_AEAD_V2  0x02u

static void write_be64(uint8_t out[8], uint64_t v) {
    for (int i = 7; i >= 0; i--) {
        out[i] = (uint8_t)(v & 0xffu);
        v >>= 8;
    }
}

static uint64_t read_be64(const uint8_t in[8]) {
    uint64_t v = 0;
    for (int i = 0; i < 8; i++) {
        v = (v << 8) | in[i];
    }
    return v;
}

int operator_ws_seal(const uint8_t key[32], uint64_t* send_seq,
    const uint8_t* plain, size_t plain_len, uint8_t** out, size_t* out_len) {
    if (!key || !send_seq || !plain || !out || !out_len) {
        return -1;
    }
    size_t frame_len = WS_AEAD_HDR_LEN + WS_AEAD_NONCE_LEN + plain_len + WS_AEAD_TAG_LEN;
    uint8_t* frame = malloc(frame_len);
    if (!frame) {
        return -1;
    }
    (*send_seq)++;
    frame[0] = WS_FRAME_AEAD_V2;
    write_be64(frame + 1, *send_seq);
    for (size_t i = 0; i < WS_AEAD_NONCE_LEN; i++) {
        frame[WS_AEAD_HDR_LEN + i] = (uint8_t)(rand() & 0xff);
    }
  {
        crypto_aead_ctx ctx;
        uint8_t mac[WS_AEAD_TAG_LEN];
        uint8_t* ct = frame + WS_AEAD_HDR_LEN + WS_AEAD_NONCE_LEN;
        crypto_aead_init_ietf(&ctx, key, frame + WS_AEAD_HDR_LEN);
        crypto_aead_write(&ctx, ct, mac, frame, WS_AEAD_HDR_LEN, plain, plain_len);
        memcpy(ct + plain_len, mac, WS_AEAD_TAG_LEN);
    }
    *out = frame;
    *out_len = frame_len;
    return 0;
}

int operator_ws_open(const uint8_t key[32], uint64_t* recv_seq,
    const uint8_t* frame, size_t frame_len, uint8_t** plain, size_t* plain_len) {
    if (!key || !recv_seq || !frame || !plain || !plain_len ||
        frame_len < WS_AEAD_HDR_LEN + WS_AEAD_NONCE_LEN + WS_AEAD_TAG_LEN ||
        frame[0] != WS_FRAME_AEAD_V2) {
        return -1;
    }
    uint64_t seq = read_be64(frame + 1);
    if (seq <= *recv_seq) {
        return -1;
    }
    const uint8_t* nonce = frame + WS_AEAD_HDR_LEN;
    const uint8_t* box = frame + WS_AEAD_HDR_LEN + WS_AEAD_NONCE_LEN;
    size_t box_len = frame_len - (WS_AEAD_HDR_LEN + WS_AEAD_NONCE_LEN);
    if (box_len < WS_AEAD_TAG_LEN) {
        return -1;
    }
    size_t msg_len = box_len - WS_AEAD_TAG_LEN;
    uint8_t* msg = malloc(msg_len ? msg_len : 1);
    if (!msg) {
        return -1;
    }
    crypto_aead_ctx ctx;
    uint8_t mac[WS_AEAD_TAG_LEN];
    size_t ct_len = box_len - WS_AEAD_TAG_LEN;
    memcpy(mac, box + ct_len, WS_AEAD_TAG_LEN);
    crypto_aead_init_ietf(&ctx, key, nonce);
    if (crypto_aead_read(&ctx, msg, mac, frame, WS_AEAD_HDR_LEN, box, ct_len) != 0) {
        free(msg);
        return -1;
    }
    *recv_seq = seq;
    *plain = msg;
    *plain_len = msg_len;
    return 0;
}