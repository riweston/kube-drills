cat <<YAML | k apply -f -
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: deny-all, namespace: {{.ns}}}
spec:
  podSelector: {}
  policyTypes: [Ingress]
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: allow-frontend-to-backend, namespace: {{.ns}}}
spec:
  podSelector: {matchLabels: {app: backend}}
  ingress:
  - from: [{podSelector: {matchLabels: {app: frontend}}}]
    ports: [{protocol: TCP, port: 80}]
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: allow-to-db, namespace: {{.ns}}}
spec:
  podSelector: {matchLabels: {app: db}}
  ingress:
  - from:                         # two list items = OR
    - podSelector: {matchLabels: {app: backend}}
    - namespaceSelector: {matchLabels: {team: ops}}
    ports: [{protocol: TCP, port: 80}]
YAML
