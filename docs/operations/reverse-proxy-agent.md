# Agent listeners behind a reverse proxy (v0.3)

HTTP/S and DoH listeners can sit behind nginx, Caddy, or a CDN redirector. Mugen must see the **real agent IP** for sessions and rate limiting, without letting clients spoof `X-Forwarded-For`.

## Profile flag

Set on the HTTP listener block:

```hcl
BehindRedir = true
```

When `BehindRedir` is **true**:

- **Client IP** for callbacks and **per-IP rate limits** uses the **first** hop in `X-Forwarded-For` (comma-separated list).
- The teamserver still accepts the connection from the proxy; trust the proxy to append the correct client address.

When **false** (default), IP is taken from `RemoteAddr` only.

## Proxy requirements

1. **Terminate TLS** at the proxy or at the teamserver — match your listener `Secure` setting.
2. **Forward** `X-Forwarded-For` with the agent source IP as the **left-most** entry (or the only entry). Example nginx:

   ```nginx
   proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
   ```

3. **Restrict** who can reach the teamserver bind port (security group / firewall). Only the redirector should connect; arbitrary clients must not send a forged `X-Forwarded-For` directly to Mugen.

4. **Preserve** profile camouflage headers, URI paths, and User-Agent on POST callbacks — the proxy must not strip custom headers required by your `.yaotl` listener.

## DoH and external C2

DoH uses `listenerClientIP` without `BehindRedir` today (direct `RemoteAddr` / Gin `ClientIP`). Put the DoH endpoint on a dedicated proxy path if you need XFF semantics.

External C2 routes follow the same body size and rate limits as HTTP; they do not apply profile header camouflage.

See also [`docs/security/http-listener-audit.md`](../security/http-listener-audit.md).