`kubectl` stopped working: the kube-apiserver on `cka-cp` is down after someone edited its
manifest.

Find **all** the problems and fix them.

**Done when:** the API is healthy again.

Tip: with the API down, use `crictl`, `/var/log/pods` and `journalctl -u kubelet`.
