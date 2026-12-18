k -n lesson-dyn delete pod writer
k apply -f - <<YAML
apiVersion: v1
kind: Pod
metadata: {name: reader, namespace: lesson-dyn}
spec:
  terminationGracePeriodSeconds: 1
  containers:
  - {name: reader, image: {{.IMG_BUSYBOX}}, command: [sleep, 1d], volumeMounts: [{name: data, mountPath: /data}]}
  volumes: [{name: data, persistentVolumeClaim: {claimName: data}}]
YAML
k -n lesson-dyn wait pod reader --for=condition=Ready --timeout=60s
