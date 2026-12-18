cat <<YAML | k apply -f -
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata: {name: web-gw, namespace: {{.ns}}}
spec:
  gatewayClassName: cka
  listeners:
  - name: https
    port: 443
    protocol: HTTPS
    hostname: {{.host}}
    tls:
      mode: Terminate
      certificateRefs: [{kind: Secret, name: web-tls}]
---
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata: {name: web-route, namespace: {{.ns}}}
spec:
  parentRefs: [{name: web-gw}]
  hostnames: [{{.host}}]
  rules:
  - matches: [{path: {type: PathPrefix, value: /v2}}]
    backendRefs: [{name: web-v2, port: 80}]
  - matches: [{path: {type: PathPrefix, value: /}}]
    backendRefs: [{name: web-v1, port: 80}]
YAML
