Node `cka-w2` was rebuilt and lost its kubeadm prerequisites. The kubelet is still running for
now, but the node would fail `kubeadm` preflight checks and won't come back cleanly after a reboot.

On `cka-w2`, following the kubeadm install docs:

1. Load the kernel modules `overlay` and `br_netfilter`, now and at every boot.
2. Set `net.bridge.bridge-nf-call-iptables`, `net.bridge.bridge-nf-call-ip6tables` and
   `net.ipv4.ip_forward` to `1`.
3. Disable swap.
4. Switch containerd to the `systemd` cgroup driver, matching the kubelet.

Every change must take effect **now and survive a reboot**.

**Done when:** `cka-w2` is `Ready`.
