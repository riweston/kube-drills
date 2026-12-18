- **Docs:** search **Gateway API** on kubernetes.io and Cmd+F `kind: HTTPRoute`. The page has a Gateway and an HTTPRoute to copy.
- **Fill in the TLS bits by asking kubectl.** The CRDs carry their schema:
  `k explain gateway.spec.listeners.tls`
  `k explain httproute.spec.rules.matches.path`
- **Order matters less than you think:** the most specific path wins, so `/v2` beats `/` whichever rule comes first.
- **Check:** `k -n {{.ns}} get gateway,httproute`. They won't be Accepted, because there's no controller.
