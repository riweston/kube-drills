k -n {{.ns}} create cm app-config --from-literal=APP_MODE=production --from-literal=APP_PORT=8080
k -n {{.ns}} create secret generic app-secret --from-literal=DB_PASSWORD=s3cr3t
cat <<YAML | k apply -f -
apiVersion: v1
kind: Pod
metadata: {name: app, namespace: {{.ns}}}
spec:
  containers:
  - name: app
    image: {{.IMG_BUSYBOX}}
    command: [sleep, 1d]
    envFrom: [{configMapRef: {name: app-config}}]
    env:
    - name: DB_PASSWORD
      valueFrom: {secretKeyRef: {name: app-secret, key: DB_PASSWORD}}
    volumeMounts:
    - {name: cfg, mountPath: /etc/app, readOnly: true}
    - {name: sec, mountPath: /etc/secret}
  volumes:
  - {name: cfg, configMap: {name: app-config}}
  - {name: sec, secret: {secretName: app-secret, defaultMode: 0400}}
YAML
