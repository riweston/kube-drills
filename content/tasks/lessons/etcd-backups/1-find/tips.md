- It's all in the static Pod manifest: `/etc/kubernetes/manifests/etcd.yaml`.
- `--listen-client-urls` has the endpoint. `--trusted-ca-file`, `--cert-file` and `--key-file` the TLS files.
  (The `peer-` ones are for etcd talking to etcd.)
- The data dir is the `hostPath` of the `etcd-data` volume.
