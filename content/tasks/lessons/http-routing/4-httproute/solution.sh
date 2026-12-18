k apply -f - <<YAML
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata: {name: web-route, namespace: lesson-http}
spec:
  parentRefs: [{name: web-gw}]
  hostnames: [app.cka.local]
  rules:
  - backendRefs: [{name: web-v1, port: 80}]
YAML
