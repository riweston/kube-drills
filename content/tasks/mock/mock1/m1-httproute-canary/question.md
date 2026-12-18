Gateway `shared-gw` in Namespace `m1-infra` only accepts routes from Namespaces that carry a
specific label (check its spec). Services `checkout-v1` and `checkout-v2` run in Namespace
`m1-canary`.

1. Allow `m1-canary` to attach routes to `shared-gw`.
2. Create HTTPRoute `checkout` in `m1-canary`, attached to listener `http` of `m1-infra/shared-gw`,
   for hostname `checkout.cka.local`, that sends:
   - requests with header `X-Canary: true` to `checkout-v2:80` only
   - all other requests 90% to `checkout-v1:80` and 10% to `checkout-v2:80`
