k patch pv pv-logs --type=json -p '[{"op":"remove","path":"/spec/claimRef"}]'
k apply -f - <<YAML
apiVersion: v1
kind: PersistentVolumeClaim
metadata: {name: pvc-archive, namespace: lesson-pv}
spec:
  storageClassName: manual
  accessModes: [ReadWriteOnce]
  resources: {requests: {storage: 500Mi}}
YAML
