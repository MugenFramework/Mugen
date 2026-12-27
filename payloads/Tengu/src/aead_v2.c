#include <stdint.h>
#include <stddef.h>
#include <stdlib.h>
#include <string.h>

#include "monocypher.h"
#include "tengu.h"

#define TENGU_FRAME_AEAD_V2 0x02u
#define TENGU_AEAD_HDR_LEN  9u
#define TENGU_AEAD_NONCE_LEN 12u
#define TENGU_AEAD_TAG_LEN  16u

uint64_t g_tengu_send_seq = 0;
uint64_t g_tengu_recv_seq = 0;
int      g_tengu_use_aead  = 0;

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

// Seal inner plaintext to [0x02][seq:8][nonce:12][ciphertext||tag].
int tengu_aead_v2_seal(uint64_t seq, const uint8_t* plain, size_t plain_len,
                       uint8_t** out, size_t* out_len) {
    if (!plain || !out || !out_len || !g_chacha_ready) {
        return -1;
    }
    size_t frame_len = TENGU_AEAD_HDR_LEN + TENGU_AEAD_NONCE_LEN + plain_len + TENGU_AEAD_TAG_LEN;
    uint8_t* frame = malloc(frame_len);
    if (!frame) {
        return -1;
    }

    frame[0] = TENGU_FRAME_AEAD_V2;
    write_be64(frame + 1, seq);
    tengu_getrandom(frame + TENGU_AEAD_HDR_LEN, TENGU_AEAD_NONCE_LEN);

    {
        crypto_aead_ctx ctx;
        uint8_t mac[TENGU_AEAD_TAG_LEN];
        uint8_t* ct = frame + TENGU_AEAD_HDR_LEN + TENGU_AEAD_NONCE_LEN;
        crypto_aead_init_ietf(&ctx, g_chacha_key, frame + TENGU_AEAD_HDR_LEN);
        crypto_aead_write(&ctx, ct, mac, frame, TENGU_AEAD_HDR_LEN, plain, plain_len);
        memcpy(ct + plain_len, mac, TENGU_AEAD_TAG_LEN);
    }

    *out = frame;
    *out_len = frame_len;
    return 0;
}

// Open frame (full AEAD blob); sets *plain and length. Caller frees *plain.
int tengu_aead_v2_open(const uint8_t* frame, size_t frame_len,
                       uint8_t** plain, size_t* plain_len) {
    if (!frame || frame_len < TENGU_AEAD_HDR_LEN + TENGU_AEAD_NONCE_LEN + TENGU_AEAD_TAG_LEN ||
        frame[0] != TENGU_FRAME_AEAD_V2 || !plain || !plain_len || !g_chacha_ready) {
        return -1;
    }

    uint64_t seq = read_be64(frame + 1);
    if (seq <= g_tengu_recv_seq) {
        return -1;
    }

    const uint8_t* nonce = frame + TENGU_AEAD_HDR_LEN;
    const uint8_t* box  = frame + TENGU_AEAD_HDR_LEN + TENGU_AEAD_NONCE_LEN;
    size_t box_len = frame_len - (TENGU_AEAD_HDR_LEN + TENGU_AEAD_NONCE_LEN);
    if (box_len < TENGU_AEAD_TAG_LEN) {
        return -1;
    }
    size_t msg_len = box_len - TENGU_AEAD_TAG_LEN;

    uint8_t* msg = malloc(msg_len ? msg_len : 1);
    if (!msg) {
        return -1;
    }

    crypto_aead_ctx ctx;
    uint8_t mac[TENGU_AEAD_TAG_LEN];
    size_t ct_len = box_len - TENGU_AEAD_TAG_LEN;
    memcpy(mac, box + ct_len, TENGU_AEAD_TAG_LEN);

    crypto_aead_init_ietf(&ctx, g_chacha_key, nonce);
    int rc = crypto_aead_read(&ctx, msg, mac, frame, TENGU_AEAD_HDR_LEN, box, ct_len);
    if (rc != 0) {
        free(msg);
        return -1;
    }

    g_tengu_recv_seq = seq;
    g_tengu_use_aead = 1;
    *plain = msg;
    *plain_len = msg_len;
    return 0;
}