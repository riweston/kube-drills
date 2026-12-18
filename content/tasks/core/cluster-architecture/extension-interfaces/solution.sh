mkdir -p {{.dir}}
# 1. CNI: the runtime loads the lexically first config in /etc/cni/net.d
ssh cka-w1 ls /etc/cni/net.d/
ssh cka-w1 ls /etc/cni/net.d/ | grep -E '\.conf(list)?$' | sort | head -1 > {{.dir}}/cni-config
f=/etc/cni/net.d/$(cat {{.dir}}/cni-config)
ssh cka-w1 "sudo jq -r '.plugins[0].type, .plugins[0].ipam.type' $f" > {{.dir}}/cni-plugins
# 2. CRI
ssh cka-w1 sudo grep containerRuntimeEndpoint /var/lib/kubelet/config.yaml
ssh cka-w1 sudo grep containerRuntimeEndpoint /var/lib/kubelet/config.yaml | awk '{print $2}' > {{.dir}}/cri-endpoint
ssh cka-w1 sudo crictl version
ssh cka-w1 sudo crictl version | awk '/RuntimeName/ {n=$2} /RuntimeVersion/ {v=$2} END {print n, v}' > {{.dir}}/runtime-version
# 3. CSI
kubectl get csidrivers
kubectl get sc
printf 'csidrivers=%s\nprovisioner=%s\n' "$(kubectl get csidrivers -o name | wc -l)" \
  "$(kubectl get sc -o jsonpath='{.items[?(@.metadata.annotations.storageclass\.kubernetes\.io/is-default-class=="true")].provisioner}')" \
  > {{.dir}}/storage
# 4. RuntimeClass
kubectl apply -f - <<YAML
apiVersion: node.k8s.io/v1
kind: RuntimeClass
metadata:
  name: {{.rc}}
handler: runc
YAML
kubectl -n {{.ns}} run app --image={{.IMG_NGINX}} --overrides='{"spec":{"runtimeClassName":"{{.rc}}"}}'
kubectl -n {{.ns}} wait pod app --for=condition=Ready --timeout=90s
