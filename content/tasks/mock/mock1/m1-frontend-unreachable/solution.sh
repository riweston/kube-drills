k -n m1-shop get endpointslices -l kubernetes.io/service-name=frontend   # none → selector typo
k -n m1-shop patch svc frontend --type=merge -p '{"spec":{"selector":{"app":"frontend"},"ports":[{"port":80,"targetPort":80}]}}'
cat <<YAML | k apply -f -
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: allow-frontend, namespace: m1-shop}
spec:
  podSelector: {matchLabels: {app: frontend}}
  ingress:
  - from: [{namespaceSelector: {}}]
    ports: [{port: 80}]
YAML
