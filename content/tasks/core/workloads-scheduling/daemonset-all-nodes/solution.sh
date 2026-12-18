cat <<YAML | k apply -f -
apiVersion: apps/v1
kind: DaemonSet
metadata: {name: node-agent, namespace: {{.ns}}, labels: {app: node-agent}}
spec:
  selector: {matchLabels: {app: node-agent}}
  template:
    metadata: {labels: {app: node-agent}}
    spec:
      tolerations: [{key: node-role.kubernetes.io/control-plane, operator: Exists, effect: NoSchedule}]
      containers:
      - name: agent
        image: {{.IMG_BUSYBOX}}
        command: [sleep, infinity]
        resources: {requests: {cpu: 5m, memory: 10Mi}}
YAML
