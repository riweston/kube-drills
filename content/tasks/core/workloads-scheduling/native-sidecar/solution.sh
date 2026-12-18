# k -n {{.ns}} edit deploy logger-app  — or apply the full spec:
cat <<'YAML' | k apply -f -
apiVersion: apps/v1
kind: Deployment
metadata: {name: logger-app, namespace: {{.ns}}}
spec:
  selector: {matchLabels: {app: logger-app}}
  template:
    metadata: {labels: {app: logger-app}}
    spec:
      initContainers:
      - name: log-shipper
        image: {{.IMG_BUSYBOX}}
        restartPolicy: Always
        command: [sh, -c, 'tail -F /var/log/app/app.log']
        volumeMounts: [{name: logs, mountPath: /var/log/app}]
      containers:
      - name: app
        image: {{.IMG_BUSYBOX}}
        command: [sh, -c, 'mkdir -p /var/log/app; while true; do echo "tick $(date)" >> /var/log/app/app.log; sleep 2; done']
        volumeMounts: [{name: logs, mountPath: /var/log/app}]
      volumes: [{name: logs, emptyDir: {}}]
YAML
k -n {{.ns}} rollout status deploy logger-app
