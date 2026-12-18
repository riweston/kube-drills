w2_ensure_joined
on $W2 "set -e
  rm -f /etc/modules-load.d/k8s.conf /etc/sysctl.d/k8s.conf
  sysctl -qw net.bridge.bridge-nf-call-ip6tables=0
  sed -i 's/SystemdCgroup = true/SystemdCgroup = false/' /etc/containerd/config.toml
  systemctl restart containerd
  [ -f /swap.img ] || { fallocate -l 256M /swap.img; chmod 600 /swap.img; mkswap /swap.img >/dev/null; }
  swapon /swap.img 2>/dev/null || true
  grep -q '^/swap.img' /etc/fstab || echo '/swap.img none swap sw 0 0' >>/etc/fstab"
