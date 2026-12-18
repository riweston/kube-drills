cat <<'YAML' | k apply -f -
apiVersion: apps/v1
kind: Deployment
metadata: {name: audit, namespace: m1-side}
spec:
  selector: {matchLabels: {app: audit}}
  template:
    metadata: {labels: {app: audit}}
    spec:
      initContainers:
      - name: audit-tail
        image: {{.IMG_BUSYBOX}}
        restartPolicy: Always
        command: [sh, -c, 'tail -F /var/log/audit/events.log']
        volumeMounts: [{name: audit-logs, mountPath: /var/log/audit}]
      containers:
      - name: auditor
        image: {{.IMG_BUSYBOX}}
        command: [sh, -c, 'mkdir -p /var/log/audit; i=0; while true; do i=$((i+1)); echo "audit-event $i" >> /var/log/audit/events.log; sleep 2; done']
        volumeMounts: [{name: audit-logs, mountPath: /var/log/audit}]
      volumes: [{name: audit-logs, emptyDir: {}}]
YAML
k -n m1-side rollout status deploy audit
