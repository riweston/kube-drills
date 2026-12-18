cat > /tmp/{{.name}}.yaml <<YAML
apiVersion: v1
kind: Pod
metadata:
  name: {{.name}}
  labels: {tier: static}
spec:
  containers:
  - name: web
    image: {{.IMG_NGINX}}
    resources: {requests: {cpu: 10m}}
YAML
# staticPodPath is in /var/lib/kubelet/config.yaml on the node
scp -q /tmp/{{.name}}.yaml cka-w1:/tmp/
ssh cka-w1 sudo cp /tmp/{{.name}}.yaml /etc/kubernetes/manifests/
cat <<YAML | k apply -f -
apiVersion: v1
kind: Service
metadata: {name: {{.name}}-svc, namespace: default}
spec:
  type: NodePort
  selector: {tier: static}
  ports: [{port: 80, targetPort: 80, nodePort: {{.port}}}]
YAML
k get pod {{.name}}-cka-w1 -o wide || true      # mirror pod appears after a few seconds
