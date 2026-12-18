- **Docs:** search **Creating Highly Available Clusters with kubeadm** and Cmd+F `upload-certs`. It gives the re-upload command, which prints the key on its last line:
  `sudo kubeadm init phase upload-certs --upload-certs`
- **Join command with the key baked in:** the `--certificate-key` flag is in `kubeadm token create -h`:
  `sudo kubeadm token create --print-join-command --certificate-key <key>`
- **Endpoint:** `k -n kube-system get cm kubeadm-config -o yaml | grep controlPlaneEndpoint`
