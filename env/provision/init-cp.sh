#!/usr/bin/env bash
# init-cp.sh — kubeadm init on cka-cp, then CNI + addons. Runs as root.
set -euxo pipefail
# shellcheck source=../../config.env
source /opt/cka/config.env
LUSER=${SUDO_USER:?run via sudo}
LHOME=$(getent passwd "$LUSER" | cut -d: -f6)
IP=$(cat /etc/cka-node-ip)
export KUBECONFIG=/etc/kubernetes/admin.conf

cat >/root/kubeadm-init.yaml <<EOF
apiVersion: kubeadm.k8s.io/v1beta4
kind: InitConfiguration
localAPIEndpoint:
  advertiseAddress: $IP
---
apiVersion: kubeadm.k8s.io/v1beta4
kind: ClusterConfiguration
controlPlaneEndpoint: cka-cp:6443
apiServer:
  certSANs: [cka-cp, "$IP"]
networking:
  podSubnet: $POD_CIDR
  serviceSubnet: $SERVICE_CIDR
---
apiVersion: kubelet.config.k8s.io/v1beta1
kind: KubeletConfiguration
cgroupDriver: systemd
EOF
kubeadm init --config /root/kubeadm-init.yaml

install -d -o "$LUSER" "$LHOME/.kube"
install -m 600 -o "$LUSER" /etc/kubernetes/admin.conf "$LHOME/.kube/config"
install -d /root/.kube && cp /etc/kubernetes/admin.conf /root/.kube/config

# --- Calico (manifest install, VXLAN so it works over any VM network) ---------
curl -fsSL "https://raw.githubusercontent.com/projectcalico/calico/${CALICO_VERSION}/manifests/calico.yaml" -o /root/calico.yaml
sed -i \
  -e 's/calico_backend: "bird"/calico_backend: "vxlan"/' \
  -e '/-bird-live$/d' -e '/-bird-ready$/d' \
  -e '/name: CALICO_IPV4POOL_IPIP$/{n;s/"Always"/"Never"/}' \
  -e '/name: CALICO_IPV4POOL_VXLAN$/{n;s/"Never"/"Always"/}' \
  -e 's|# - name: CALICO_IPV4POOL_CIDR|- name: CALICO_IPV4POOL_CIDR|' \
  -e "s|#   value: \"192.168.0.0/16\"|  value: \"${POD_CIDR}\"|" \
  -e '/name: IP$/{n;s|value: "autodetect"|value: "autodetect"\n            - name: IP_AUTODETECTION_METHOD\n              value: "kubernetes-internal-ip"|}' \
  /root/calico.yaml
kubectl apply -f /root/calico.yaml >/dev/null
kubectl wait node cka-cp --for=condition=Ready --timeout=300s

bash /opt/cka/env/provision/etcd-tools.sh

# --- metrics-server ------------------------------------------------------------
kubectl apply -f "https://github.com/kubernetes-sigs/metrics-server/releases/download/${METRICS_SERVER_VERSION}/components.yaml" >/dev/null
kubectl -n kube-system patch deploy metrics-server --type=json \
  -p '[{"op":"add","path":"/spec/template/spec/containers/0/args/-","value":"--kubelet-insecure-tls"}]'

# --- local-path provisioner (default StorageClass) -----------------------------
kubectl apply -f "https://raw.githubusercontent.com/rancher/local-path-provisioner/${LOCAL_PATH_VERSION}/deploy/local-path-storage.yaml" >/dev/null
kubectl annotate sc local-path storageclass.kubernetes.io/is-default-class=true --overwrite

# --- Gateway API CRDs (no controller: Gateway/HTTPRoute tasks are graded on spec)
kubectl apply --server-side -f "https://github.com/kubernetes-sigs/gateway-api/releases/download/${GATEWAY_API_VERSION}/standard-install.yaml" >/dev/null

# --- runner state ----------------------------------------------------------------
mkdir -p /var/lib/cka
echo "$LUSER" >/var/lib/cka/user
kubectl -n kube-system rollout status deploy/coredns --timeout=300s
kubectl -n kube-system get cm coredns -o json \
  | jq 'del(.metadata.resourceVersion,.metadata.uid,.metadata.creationTimestamp,.metadata.managedFields,.metadata.annotations)' \
  >/var/lib/cka/coredns-cm.json
mkdir -p /var/lib/cka/manifests-orig && cp /etc/kubernetes/manifests/*.yaml /var/lib/cka/manifests-orig/

# the engine (cka CLI + web UI) is installed by install-engine.sh via ./cka build

echo "init done"
