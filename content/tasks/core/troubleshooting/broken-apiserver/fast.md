- **With kubectl down, go one layer lower:**
  `sudo crictl ps -a | grep apiserver`, then `sudo crictl logs <id>` shows flag errors.
  `sudo journalctl -u kubelet | grep apiserver | tail` shows YAML errors, where the container never starts.
- **Look up a flag** instead of guessing: in the docs, search **kube-apiserver** (the command-line reference page) and Cmd+F the flag name.
- **Before editing, back the manifest up *outside* the manifests folder.** `sudo cp /etc/kubernetes/manifests/kube-apiserver.yaml ~/` works, because a copy left in that folder gets run as a second Pod.
- **Ports to remember:** etcd clients use 2379, peers use 2380.
- **Wait for it:** `watch sudo crictl ps`. Then `k get --raw=/readyz`.
