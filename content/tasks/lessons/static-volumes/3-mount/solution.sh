k apply -f - <<'YAML'
apiVersion: apps/v1
kind: Deployment
metadata: {name: log-writer, namespace: lesson-pv}
spec:
  selector: {matchLabels: {app: log-writer}}
  template:
    metadata: {labels: {app: log-writer}}
    spec:
      terminationGracePeriodSeconds: 1
      containers:
      - name: writer
        image: {{.IMG_BUSYBOX}}
        command: [sh, -c, 'while true; do date >> /logs/out.log; sleep 5; done']
        volumeMounts: [{name: logs, mountPath: /logs}]
      volumes: [{name: logs, persistentVolumeClaim: {claimName: pvc-logs}}]
YAML
k -n lesson-pv rollout status deploy log-writer
