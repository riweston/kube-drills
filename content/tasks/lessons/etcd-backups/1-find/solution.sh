grep -E 'listen-client-urls|trusted-ca-file|cert-file|key-file|data-dir' /etc/kubernetes/manifests/etcd.yaml
echo https://127.0.0.1:2379 > {{.dir}}/endpoint
printf '%s\n' /etc/kubernetes/pki/etcd/ca.crt /etc/kubernetes/pki/etcd/server.crt /etc/kubernetes/pki/etcd/server.key > {{.dir}}/tls
echo /var/lib/etcd > {{.dir}}/data-dir
