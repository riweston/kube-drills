k apply -f - <<YAML
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata: {name: web-gw, namespace: lesson-http}
spec:
  gatewayClassName: cka
  listeners: [{name: http, port: 80, protocol: HTTP}]
YAML
