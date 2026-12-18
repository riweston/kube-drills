k label ns lesson-np-ops team=ops
k apply -f - <<YAML
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: allow-to-db, namespace: lesson-np}
spec:
  podSelector: {matchLabels: {app: db}}
  ingress:
  - from:
    - podSelector: {matchLabels: {app: backend}}
    - namespaceSelector: {matchLabels: {team: ops}}
    ports: [{protocol: TCP, port: 80}]
YAML
