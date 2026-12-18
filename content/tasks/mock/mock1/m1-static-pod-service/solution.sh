cat > /tmp/static-cache.yaml <<YAML
apiVersion: v1
kind: Pod
metadata: {name: static-cache, labels: {app: static-cache}}
spec:
  containers:
  - name: web
    image: {{.IMG_NGINX}}
    resources: {requests: {cpu: 10m, memory: 20Mi}}
YAML
scp -q /tmp/static-cache.yaml cka-w1:/tmp/
ssh cka-w1 sudo mv /tmp/static-cache.yaml /etc/kubernetes/manifests/static-cache.yaml
k create service clusterip static-cache --tcp=80:80     # selector app=static-cache
