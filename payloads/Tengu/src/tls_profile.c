#include "tls_profile.h"

typedef struct {
    const char* tls12_ciphers;
    const char* tls13_ciphers;
    const char* ec_curves;
} TlsProfile;

/* Browser-ish cipher / curve orderings (OpenSSL names). */
static const TlsProfile k_profiles[] = {
    {
        "ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:"
        "ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:"
        "ECDHE-ECDSA-CHACHA20-POLY1305:ECDHE-RSA-CHACHA20-POLY1305",
        "TLS_AES_128_GCM_SHA256:TLS_AES_256_GCM_SHA384:TLS_CHACHA20_POLY1305_SHA256",
        "X25519:P-256:P-384",
    },
    {
        "ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:"
        "ECDHE-ECDSA-CHACHA20-POLY1305:ECDHE-RSA-CHACHA20-POLY1305:"
        "ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256",
        "TLS_CHACHA20_POLY1305_SHA256:TLS_AES_256_GCM_SHA384:TLS_AES_128_GCM_SHA256",
        "X25519:P-384:P-256",
    },
    {
        "ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-GCM-SHA384:"
        "ECDHE-RSA-CHACHA20-POLY1305:DHE-RSA-AES128-GCM-SHA256:"
        "DHE-RSA-AES256-GCM-SHA384",
        "TLS_AES_128_GCM_SHA256:TLS_AES_256_GCM_SHA384",
        "P-256:X25519:P-384",
    },
    {
        "ECDHE-RSA-CHACHA20-POLY1305:ECDHE-RSA-AES256-GCM-SHA384:"
        "ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-CHACHA20-POLY1305:"
        "ECDHE-ECDSA-AES128-GCM-SHA256",
        "TLS_CHACHA20_POLY1305_SHA256:TLS_AES_128_GCM_SHA256:TLS_AES_256_GCM_SHA384",
        "P-384:P-256:X25519",
    },
};

static unsigned g_tls_idx;
static unsigned g_tls_seed;

void tengu_tls_profile_seed(unsigned int seed)
{
    g_tls_seed = seed;
    g_tls_idx  = seed % (sizeof(k_profiles) / sizeof(k_profiles[0]));
}

void tengu_curl_apply_tls_profile(CURL* curl)
{
    if (!curl)
        return;

    const TlsProfile* p = &k_profiles[g_tls_idx % (sizeof(k_profiles) / sizeof(k_profiles[0]))];
    g_tls_idx = (g_tls_idx + 1 + (g_tls_seed & 3)) % (sizeof(k_profiles) / sizeof(k_profiles[0]));

    if (p->tls12_ciphers)
        curl_easy_setopt(curl, CURLOPT_SSL_CIPHER_LIST, p->tls12_ciphers);

#ifdef CURLOPT_TLS13_CIPHERS
    if (p->tls13_ciphers)
        curl_easy_setopt(curl, CURLOPT_TLS13_CIPHERS, p->tls13_ciphers);
#endif
#ifdef CURLOPT_SSL_EC_CURVES
    if (p->ec_curves)
        curl_easy_setopt(curl, CURLOPT_SSL_EC_CURVES, p->ec_curves);
#endif
#ifdef CURLOPT_SSLVERSION
    curl_easy_setopt(curl, CURLOPT_SSLVERSION, (long)(CURL_SSLVERSION_TLSv1_2 | CURL_SSLVERSION_MAX_TLSv1_3));
#endif
}