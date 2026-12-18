The Gateway API CRDs and GatewayClass `cka` already exist. No controller runs in this lab, so the
status won't change to Accepted. You're graded on the spec.

In Namespace `{{.ns}}`:

1. Create Gateway `web-gw` with:
   - class `cka`
   - one listener named `https` on port `443`, protocol `HTTPS`, hostname `{{.host}}`
   - TLS terminated with Secret `web-tls`
2. Create HTTPRoute `web-route`, attached to `web-gw`, for hostname `{{.host}}`, that sends:
   - path prefix `/v2` to Service `web-v2:80`
   - everything else (`/`) to Service `web-v1:80`
