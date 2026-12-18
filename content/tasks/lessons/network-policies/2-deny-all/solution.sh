k apply -f - <<YAML
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: deny-all, namespace: lesson-np}
spec:
  podSelector: {}
  policyTypes: [Ingress]
YAML
