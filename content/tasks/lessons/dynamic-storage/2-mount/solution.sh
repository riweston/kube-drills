k apply -f - <<YAML
apiVersion: v1
kind: Pod
metadata: {name: writer, namespace: lesson-dyn}
spec:
  terminationGracePeriodSeconds: 1
  containers:
  - name: writer
    image: {{.IMG_BUSYBOX}}
    command: [sh, -c, "echo hello > /data/hello; sleep 1d"]
    volumeMounts: [{name: data, mountPath: /data}]
  volumes:
  - name: data
    persistentVolumeClaim: {claimName: data}
YAML
k -n lesson-dyn wait pod writer --for=condition=Ready --timeout=60s
