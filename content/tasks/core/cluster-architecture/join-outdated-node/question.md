Node `cka-w2` runs an older Kubernetes (v{{.K8S_PREV}}) and is not part of the cluster. Its apt repo
is configured in `/etc/apt/sources.list.d/kubernetes.list`.

1. Upgrade `kubeadm`, `kubelet` and `kubectl` on `cka-w2` to the **exact** version running
   on the control plane (`cka-cp`). Hold all three packages again afterwards.
2. Join `cka-w2` to the cluster with kubeadm.

**Done when:** `cka-w2` is `Ready`.
