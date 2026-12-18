k apply -f - <<'YAML'
apiVersion: v1
kind: LimitRange
metadata: {name: defaults, namespace: lesson-resources}
spec:
  limits:
  - type: Container
    defaultRequest: {cpu: 50m, memory: 32Mi}
    default: {cpu: 100m, memory: 64Mi}
YAML
k -n lesson-resources run scratch --image={{.IMG_BUSYBOX}} --command -- sleep 1d
k -n lesson-resources get pod scratch -o jsonpath='{.spec.containers[0].resources}'; echo
