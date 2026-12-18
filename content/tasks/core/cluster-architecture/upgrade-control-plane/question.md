The cluster runs v{{.K8S_VERSION}}.

1. Drain the control-plane node `cka-cp`.
2. Upgrade kubeadm, the control-plane components, kubelet and kubectl on `cka-cp` to the
   **latest patch** release of **v{{.K8S_NEXT}}**.
3. Make `cka-cp` schedulable again.

Don't upgrade the worker nodes.
