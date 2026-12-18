k -n {{.ns}} create quota compute --hard=requests.cpu=1,requests.memory=1Gi,limits.cpu=2,limits.memory=2Gi,pods=10
cat <<YAML | k apply -f -
apiVersion: v1
kind: LimitRange
metadata: {name: defaults, namespace: {{.ns}}}
spec:
  limits:
  - type: Container
    defaultRequest: {cpu: 100m, memory: 128Mi}
    default: {cpu: 200m, memory: 256Mi}
YAML
k create priorityclass critical-apps --value=1000000 --description="business critical"
k -n {{.ns}} create deploy important --image={{.IMG_NGINX}} --replicas=2 $do > /tmp/important.yaml
sed -i 's/^    spec:$/    spec:\n      priorityClassName: critical-apps/' /tmp/important.yaml
k apply -f /tmp/important.yaml
