k describe node cka-cp | grep -i taints
cat <<YAML | k apply -f -
apiVersion: v1
kind: Pod
metadata: {name: cp-pod, namespace: {{.ns}}}
spec:
  nodeSelector: {node-role.kubernetes.io/control-plane: ""}
  tolerations: [{key: node-role.kubernetes.io/control-plane, operator: Exists, effect: NoSchedule}]
  containers: [{name: cp-pod, image: {{.IMG_HTTPD}}}]
YAML
k label node cka-w1 disk=ssd --overwrite
cat <<YAML | k apply -f -
apiVersion: apps/v1
kind: Deployment
metadata: {name: fast, namespace: {{.ns}}}
spec:
  replicas: 2
  selector: {matchLabels: {app: fast}}
  template:
    metadata: {labels: {app: fast}}
    spec:
      affinity:
        nodeAffinity:
          requiredDuringSchedulingIgnoredDuringExecution:
            nodeSelectorTerms:
            - matchExpressions: [{key: disk, operator: In, values: [ssd, nvme]}]
      containers: [{name: nginx, image: {{.IMG_NGINX}}}]
YAML
