cat <<'YAML' | k apply -f -
apiVersion: v1
kind: PersistentVolume
metadata: {name: pv-logs}
spec:
  capacity: {storage: 1Gi}
  accessModes: [ReadWriteOnce]
  persistentVolumeReclaimPolicy: Retain
  storageClassName: manual
  hostPath: {path: /srv/pv-logs}
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata: {name: pvc-logs, namespace: {{.ns}}}
spec:
  storageClassName: manual
  accessModes: [ReadWriteOnce]
  resources: {requests: {storage: 500Mi}}
---
apiVersion: apps/v1
kind: Deployment
metadata: {name: log-writer, namespace: {{.ns}}}
spec:
  selector: {matchLabels: {app: log-writer}}
  template:
    metadata: {labels: {app: log-writer}}
    spec:
      containers:
      - name: writer
        image: {{.IMG_BUSYBOX}}
        command: [sh, -c, 'while true; do date >> /logs/out.log; sleep 5; done']
        volumeMounts: [{name: logs, mountPath: /logs}]
      volumes: [{name: logs, persistentVolumeClaim: {claimName: pvc-logs}}]
YAML
