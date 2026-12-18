k annotate sc local-path storageclass.kubernetes.io/is-default-class=false --overwrite
cat <<YAML | k apply -f -
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: retain-local
  annotations: {storageclass.kubernetes.io/is-default-class: "true"}
provisioner: rancher.io/local-path
reclaimPolicy: Retain
volumeBindingMode: WaitForFirstConsumer
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata: {name: claim, namespace: m1-st}
spec:
  accessModes: [ReadWriteOnce]
  resources: {requests: {storage: 300Mi}}
---
apiVersion: v1
kind: Pod
metadata: {name: consumer, namespace: m1-st}
spec:
  containers:
  - {name: web, image: {{.IMG_NGINX}}, volumeMounts: [{name: data, mountPath: /usr/share/nginx/html}]}
  volumes: [{name: data, persistentVolumeClaim: {claimName: claim}}]
YAML
k -n m1-st wait pvc claim --for=jsonpath='{.status.phase}'=Bound --timeout=90s
k -n m1-st get pvc claim -o jsonpath='{.spec.volumeName}' > {{.dir}}/pv-name
