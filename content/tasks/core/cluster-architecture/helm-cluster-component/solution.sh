helm repo add cka http://localhost:8879 --force-update && helm repo update
helm show values cka/node-agent --version 1.0.0          # crds.install, tolerations
mkdir -p {{.dir}}
helm template agent cka/node-agent --version 1.0.0 -n {{.ns}} --set crds.install=false > {{.dir}}/agent.yaml
cat > /tmp/agent-values.yaml <<'V'
crds:
  install: false
tolerations:
  - key: node-role.kubernetes.io/control-plane
    operator: Exists
    effect: NoSchedule
V
helm install agent cka/node-agent --version 1.0.0 -n {{.ns}} --create-namespace -f /tmp/agent-values.yaml
kubectl -n {{.ns}} rollout status ds/agent-node-agent --timeout=120s
kubectl -n {{.ns}} get pods -o wide
