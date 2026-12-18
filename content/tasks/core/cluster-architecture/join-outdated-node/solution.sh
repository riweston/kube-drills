V=$(kubectl get node cka-cp -o jsonpath='{.status.nodeInfo.kubeletVersion}')   # e.g. v1.35.10
M=$(sed -E 's/^v([0-9]+\.[0-9]+).*/\1/' <<<"$V"); P=${V#v}
ssh cka-w2 sudo bash -s "$M" "$P" <<'SH'
set -e
M=$1 P=$2
sed -i -E "s#/v1\.[0-9]+/#/v$M/#" /etc/apt/sources.list.d/kubernetes.list
apt-get update -qq
V=$(apt-cache madison kubeadm | awk -v p="$P-" 'index($3,p)==1{print $3; exit}')
apt-mark unhold kubeadm kubelet kubectl
DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --allow-change-held-packages kubeadm=$V kubelet=$V kubectl=$V
apt-mark hold kubeadm kubelet kubectl
systemctl daemon-reload && systemctl restart kubelet
SH
JOIN=$(sudo kubeadm token create --print-join-command)
ssh cka-w2 "sudo $JOIN"
until k get node cka-w2 >/dev/null 2>&1; do sleep 2; done     # the Node object appears a moment after join
k wait node cka-w2 --for=condition=Ready --timeout=300s
