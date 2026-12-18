cat > /tmp/web-static.yaml <<'YAML'
apiVersion: v1
kind: Pod
metadata:
  name: web-static
  labels: {run: web-static, tier: static}
spec:
  containers:
  - name: web-static
    image: {{.IMG_NGINX}}
    resources: {requests: {cpu: 10m}}
YAML
f=$(ssh cka-w1 "grep -l 'name: web-static' /etc/kubernetes/manifests/*")
scp -q /tmp/web-static.yaml cka-w1:/tmp/
ssh cka-w1 sudo cp /tmp/web-static.yaml "$f"
sleep 15
