k apply -f - <<YAML
apiVersion: node.k8s.io/v1
kind: RuntimeClass
metadata: {name: lesson-runc}
handler: runc
---
apiVersion: v1
kind: Pod
metadata: {name: app, namespace: lesson-ext}
spec:
  runtimeClassName: lesson-runc
  containers: [{name: app, image: {{.IMG_NGINX}}}]
YAML
k -n lesson-ext wait pod app --for=condition=Ready --timeout=60s
