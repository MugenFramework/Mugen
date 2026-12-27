/* Standalone check against teamserver golden vector (build from payloads/Tengu). */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <stdint.h>

#include "monocypher.h"
#include "tengu.h"

#define TENGU_AEAD_HDR_LEN 9u
#define TENGU_AEAD_NONCE_LEN 12u
#define TENGU_AEAD_TAG_LEN 16u

static int hex_nibble(char c) {
    if (c >= '0' && c <= '9') return c - '0';
    if (c >= 'a' && c <= 'f') return c - 'a' + 10;
    if (c >= 'A' && c <= 'F') return c - 'A' + 10;
    return -1;
}

static int hex_decode(const char* hex, uint8_t** out, size_t* out_len) {
    size_t n = strlen(hex);
    if (n % 2) return -1;
    *out_len = n / 2;
    uint8_t* buf = malloc(*out_len);
    if (!buf) return -1;
    for (size_t i = 0; i < *out_len; i++) {
        int hi = hex_nibble(hex[2 * i]);
        int lo = hex_nibble(hex[2 * i + 1]);
        if (hi < 0 || lo < 0) { free(buf); return -1; }
        buf[i] = (uint8_t)((hi << 4) | lo);
    }
    *out = buf;
    return 0;
}

/* minimal stubs for link */
uint8_t g_chacha_key[32];
int g_chacha_ready = 1;
uint64_t g_tengu_send_seq;
uint64_t g_tengu_recv_seq;
int g_tengu_use_aead;

void tengu_getrandom(uint8_t* out, size_t len) {
    (void)out;
    (void)len;
}

static int open_golden_frame(const uint8_t* frame, size_t frame_len,
                             const uint8_t key[32], uint8_t** plain, size_t* plain_len) {
    if (frame_len < TENGU_AEAD_HDR_LEN + TENGU_AEAD_NONCE_LEN + TENGU_AEAD_TAG_LEN) return -1;
    const uint8_t* nonce = frame + TENGU_AEAD_HDR_LEN;
    const uint8_t* box = frame + TENGU_AEAD_HDR_LEN + TENGU_AEAD_NONCE_LEN;
    size_t box_len = frame_len - (TENGU_AEAD_HDR_LEN + TENGU_AEAD_NONCE_LEN);
    size_t ct_len = box_len - TENGU_AEAD_TAG_LEN;
    uint8_t* msg = malloc(ct_len ? ct_len : 1);
    if (!msg) return -1;
    uint8_t mac[TENGU_AEAD_TAG_LEN];
    memcpy(mac, box + ct_len, TENGU_AEAD_TAG_LEN);
    crypto_aead_ctx ctx;
    crypto_aead_init_ietf(&ctx, key, nonce);
    if (crypto_aead_read(&ctx, msg, mac, frame, TENGU_AEAD_HDR_LEN, box, ct_len) != 0) {
        free(msg);
        return -1;
    }
    *plain = msg;
    *plain_len = ct_len;
    return 0;
}

int main(void) {
    const char* key_hex =
        "1111111111111111111111111111111111111111111111111111111111111111";
    const char* frame_hex =
        "02000000000000000178d71bc007b98b2fff36443e6118555b05afab4fc81b6dae9c114e2d152cc258d31880c52fb5ebec08";
    const char* plain_hex = "636865636b2d696e20626f6479";

    uint8_t *key = NULL, *frame = NULL, *want_pt = NULL, *got_pt = NULL;
    size_t key_len, frame_len, want_len, got_len;
    if (hex_decode(key_hex, &key, &key_len) || key_len != 32) return 2;
    if (hex_decode(frame_hex, &frame, &frame_len)) return 2;
    if (hex_decode(plain_hex, &want_pt, &want_len)) return 2;
    memcpy(g_chacha_key, key, 32);

    if (open_golden_frame(frame, frame_len, key, &got_pt, &got_len) != 0) {
        fprintf(stderr, "open failed\n");
        return 1;
    }
    if (got_len != want_len || memcmp(got_pt, want_pt, want_len) != 0) {
        fprintf(stderr, "plaintext mismatch\n");
        return 1;
    }
    printf("OK golden vector\n");
    return 0;
}