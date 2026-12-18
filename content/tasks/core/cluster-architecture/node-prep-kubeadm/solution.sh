ssh cka-w2 'sudo bash -s' <<'NODE'
set -e
# 1. modules
printf 'overlay\nbr_netfilter\n' >/etc/modules-load.d/k8s.conf
modprobe overlay; modprobe br_netfilter
# 2. sysctls (kubeadm docs: /etc/sysctl.d/k8s.conf)
cat >/etc/sysctl.d/k8s.conf <<EOT
net.bridge.bridge-nf-call-iptables  = 1
net.bridge.bridge-nf-call-ip6tables = 1
net.ipv4.ip_forward                 = 1
EOT
sysctl --system >/dev/null
# 3. swap
swapoff -a
sed -i '/\sswap\s/ s/^/#/' /etc/fstab
# 4. cgroup driver: kubelet's cgroupDriver is systemd (/var/lib/kubelet/config.yaml)
grep cgroupDriver /var/lib/kubelet/config.yaml
sed -i 's/SystemdCgroup = false/SystemdCgroup = true/' /etc/containerd/config.toml
systemctl restart containerd
NODE
kubectl wait node cka-w2 --for=condition=Ready --timeout=120s
