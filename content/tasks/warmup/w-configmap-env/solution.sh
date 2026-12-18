k -n wu-config create cm app-config --from-literal=MODE=production
k apply -f - <<'YAML'
apiVersion: v1
kind: Pod
metadata: {name: app, namespace: wu-config}
spec:
  containers:
  - name: app
    image: {{.IMG_BUSYBOX}}
    command: [sleep, "3600"]
    env:
    - name: MODE
      valueFrom:
        configMapKeyRef: {name: app-config, key: MODE}
YAML
