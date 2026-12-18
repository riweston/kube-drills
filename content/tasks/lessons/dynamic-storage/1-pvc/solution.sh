k apply -f - <<YAML
apiVersion: v1
kind: PersistentVolumeClaim
metadata: {name: data, namespace: lesson-dyn}
spec:
  accessModes: [ReadWriteOnce]
  resources: {requests: {storage: 100Mi}}
YAML
k -n lesson-dyn get pvc data -o jsonpath='{.spec.storageClassName}' > {{.dir}}/class
k -n lesson-dyn get pvc data -o jsonpath='{.status.phase}' > {{.dir}}/status
