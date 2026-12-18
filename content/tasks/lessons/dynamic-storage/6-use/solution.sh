k apply -f - <<YAML
apiVersion: v1
kind: PersistentVolumeClaim
metadata: {name: archive, namespace: lesson-dyn}
spec:
  accessModes: [ReadWriteOnce]
  resources: {requests: {storage: 200Mi}}
---
apiVersion: v1
kind: Pod
metadata: {name: archiver, namespace: lesson-dyn}
spec:
  terminationGracePeriodSeconds: 1
  containers:
  - {name: archiver, image: {{.IMG_BUSYBOX}}, command: [sleep, 1d], volumeMounts: [{name: archive, mountPath: /archive}]}
  volumes: [{name: archive, persistentVolumeClaim: {claimName: archive}}]
YAML
k -n lesson-dyn wait pod archiver --for=condition=Ready --timeout=60s
