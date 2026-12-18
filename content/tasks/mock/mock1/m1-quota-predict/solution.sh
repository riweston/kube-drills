k -n m1-quota create quota team-quota --hard=pods=5,requests.cpu=500m,limits.memory=1Gi
cat <<YAML | k apply -f -
apiVersion: v1
kind: LimitRange
metadata: {name: container-defaults, namespace: m1-quota}
spec:
  limits:
  - type: Container
    default: {cpu: 100m, memory: 128Mi}
    defaultRequest: {cpu: 50m, memory: 64Mi}
    max: {memory: 256Mi}
YAML
k -n m1-quota create deploy filler --image={{.IMG_BUSYBOX}} --replicas=6 -- sleep 1d
sleep 10
k -n m1-quota describe rs | grep -i 'exceeded quota' | head -1 || true
# 6×50m = 300m CPU and 6×128Mi < 1Gi, so the pods=5 limit is what bites
k -n m1-quota get pod -l app=filler --no-headers | wc -l > {{.dir}}/pods
