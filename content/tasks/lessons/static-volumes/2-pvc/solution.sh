k apply -f - <<YAML
apiVersion: v1
kind: PersistentVolumeClaim
metadata: {name: pvc-logs, namespace: lesson-pv}
spec:
  storageClassName: manual
  accessModes: [ReadWriteOnce]
  resources: {requests: {storage: 500Mi}}
YAML
sleep 3
k -n lesson-pv get pvc pvc-logs -o jsonpath='{.status.capacity.storage}' > {{.dir}}/capacity
