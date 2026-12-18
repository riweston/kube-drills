- **Docs:** search **Operating etcd clusters for Kubernetes** and Cmd+F `snapshot restore`.
  `sudo etcdutl snapshot restore {{.dir}}/snapshot.db --data-dir /var/lib/etcd-restore-{{.nonce}}`
- **Point etcd at it:** `sudo vim /etc/kubernetes/manifests/etcd.yaml`, `/hostPath`, and change only that volume's `path:`. The kubelet restarts etcd when the file is saved.
- **Wait, don't poke:** `watch sudo crictl ps`. The API takes about a minute to come back.
- **Check:** `k -n etcd-lab get cm marker`
