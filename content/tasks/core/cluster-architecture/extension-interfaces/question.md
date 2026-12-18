Kubernetes talks to the network, the container runtime and storage through plug-in interfaces:
CNI, CRI and CSI. Find out what this cluster uses. Where it matters, answer for node `cka-w1`.

1. **CNI.** Write the name of the CNI config file the runtime on `cka-w1` loads (the file name
   only, not its path) to `{{.dir}}/cni-config`. Then write the `type` of that file's first plugin
   and the `type` of its IPAM plugin to `{{.dir}}/cni-plugins`, one per line.
2. **CRI.** Write the endpoint the kubelet on `cka-w1` uses to reach its container runtime to
   `{{.dir}}/cri-endpoint`. Then write the runtime's name and version, as `crictl version` reports
   them, to `{{.dir}}/runtime-version` in the form `<name> <version>`, for example `cri-o 1.31.0`.
3. **CSI.** Write the following to `{{.dir}}/storage`, in exactly this format:
   ```
   csidrivers=<number of CSIDriver objects in the cluster>
   provisioner=<provisioner of the default StorageClass>
   ```
4. Create RuntimeClass `{{.rc}}` that uses the CRI handler `runc`, and run Pod `app`
   (image `{{.IMG_NGINX}}`) in Namespace `{{.ns}}` with it.
