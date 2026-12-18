k -n m1-infra get gateway shared-gw -o yaml | grep -A4 allowedRoutes
k label ns m1-canary gateway-access=true
cat <<YAML | k apply -f -
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata: {name: checkout, namespace: m1-canary}
spec:
  parentRefs: [{name: shared-gw, namespace: m1-infra, sectionName: http}]
  hostnames: [checkout.cka.local]
  rules:
  - matches: [{headers: [{name: X-Canary, value: "true"}]}]
    backendRefs: [{name: checkout-v2, port: 80}]
  - backendRefs:
    - {name: checkout-v1, port: 80, weight: 90}
    - {name: checkout-v2, port: 80, weight: 10}
YAML
