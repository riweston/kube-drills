#!/usr/bin/env bash
# base.sh <hostname> <k8s-minor> — runs as root in every VM.
# containerd + kubeadm/kubelet/kubectl + the tools the exam terminal has.
set -euxo pipefail
NAME=$1 MINOR=$2
# shellcheck source=../../config.env
source /opt/cka/config.env
export DEBIAN_FRONTEND=noninteractive NEEDRESTART_MODE=a
LUSER=${SUDO_USER:-}

# --- identity ----------------------------------------------------------------
hostnamectl set-hostname "$NAME"
echo 'preserve_hostname: true' >/etc/cloud/cloud.cfg.d/99-cka.cfg

node_ip() {
  local ip
  ip=$(ip -4 -o addr show dev lima0 2>/dev/null | awk '{print $4}' | cut -d/ -f1 | head -1)
  [ -n "$ip" ] || ip=$(ip -4 -o addr show scope global | awk '{print $4}' | cut -d/ -f1 | grep -v '^192\.168\.5\.' | head -1)
  echo "$ip"
}
IP=$(node_ip)
[ -n "$IP" ] || { echo "no VM-network (lima0) address found"; exit 1; }
echo "$IP" >/etc/cka-node-ip

# --- kernel prereqs ----------------------------------------------------------
swapoff -a || true
sed -i '/\sswap\s/ s/^/#/' /etc/fstab
printf 'overlay\nbr_netfilter\n' >/etc/modules-load.d/k8s.conf
modprobe overlay; modprobe br_netfilter
cat >/etc/sysctl.d/k8s.conf <<EOF
net.bridge.bridge-nf-call-iptables  = 1
net.bridge.bridge-nf-call-ip6tables = 1
net.ipv4.ip_forward                 = 1
EOF
sysctl --system >/dev/null

# --- packages ------------------------------------------------------------------
apt-get update -qq
apt-get install -y -qq containerd apt-transport-https ca-certificates curl gpg jq vim \
  bash-completion etcd-client tree tmux netcat-openbsd dnsutils openssl >/dev/null

mkdir -p /etc/containerd
containerd config default >/etc/containerd/config.toml
sed -i 's/SystemdCgroup = false/SystemdCgroup = true/' /etc/containerd/config.toml
systemctl restart containerd
systemctl enable containerd

mkdir -p /etc/apt/keyrings
curl -fsSL "https://pkgs.k8s.io/core:/stable:/v${MINOR}/deb/Release.key" | gpg --batch --yes --dearmor -o /etc/apt/keyrings/kubernetes-apt-keyring.gpg
echo "deb [signed-by=/etc/apt/keyrings/kubernetes-apt-keyring.gpg] https://pkgs.k8s.io/core:/stable:/v${MINOR}/deb/ /" >/etc/apt/sources.list.d/kubernetes.list
apt-get update -qq
apt-get install -y -qq kubelet kubeadm kubectl cri-tools >/dev/null
apt-mark hold kubelet kubeadm kubectl cri-tools
echo "KUBELET_EXTRA_ARGS=--node-ip=$IP" >/etc/default/kubelet
systemctl enable kubelet

cat >/etc/crictl.yaml <<EOF
runtime-endpoint: unix:///run/containerd/containerd.sock
image-endpoint: unix:///run/containerd/containerd.sock
timeout: 10
EOF

if ! command -v helm >/dev/null; then
  curl -fsSL https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | bash >/dev/null
fi

for img in $PREPULL_IMAGES; do crictl pull "docker.io/library/$img" >/dev/null || true; done

# --- shell ergonomics (mirrors the exam terminal) ------------------------------
cat >/etc/profile.d/zz-cka.sh <<'EOF'
# sourced from /etc/bash.bashrc too
[ -n "${BASH_VERSION:-}" ] || return 0
[ -f /usr/share/bash-completion/bash_completion ] && . /usr/share/bash-completion/bash_completion
alias k=kubectl
command -v kubectl >/dev/null && { source <(kubectl completion bash); complete -o default -F __start_kubectl k; }
command -v helm >/dev/null && source <(helm completion bash)
export do="--dry-run=client -o yaml"
export now="--force --grace-period 0"
__cka_timer() {
  [ -r /var/lib/cka/exam ] || return 0
  local start set; read -r set start </var/lib/cka/exam
  local left=$(( start + 7200 - $(date +%s) ))
  if (( left > 0 )); then printf '[%s %02d:%02d left] ' "$set" $((left/3600)) $(((left%3600)/60)); else printf '[%s TIME UP] ' "$set"; fi
}
PS1='\[\e[33m\]$(__cka_timer)\[\e[0m\]\u@\h:\w\$ '
EOF
grep -q zz-cka /etc/bash.bashrc || echo '. /etc/profile.d/zz-cka.sh' >>/etc/bash.bashrc
cat >/etc/vim/vimrc.local <<'EOF'
set expandtab tabstop=2 shiftwidth=2 softtabstop=2 autoindent
syntax on
EOF

mkdir -p /opt/course && chmod 777 /opt/course
echo "base provisioning done: $NAME ($IP) k8s v$MINOR user=$LUSER"
