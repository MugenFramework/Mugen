#ifndef TENGU_TLS_PROFILE_H
#define TENGU_TLS_PROFILE_H

#include <curl/curl.h>

/* Rotate OpenSSL/curl TLS parameters (cipher order, TLS1.3 suites, EC curves)
 * per request to avoid a static JA3-like fingerprint. Not full ClientHello spoofing. */
void tengu_curl_apply_tls_profile(CURL* curl);

void tengu_tls_profile_seed(unsigned int seed);

#endif