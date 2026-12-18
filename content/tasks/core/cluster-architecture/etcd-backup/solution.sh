grep -E 'listen-client|cert-file|key-file|trusted-ca|data-dir' /etc/kubernetes/manifests/etcd.yaml
sudo etcdctl --endpoints=https://127.0.0.1:2379 \
  --cacert=/etc/kubernetes/pki/etcd/ca.crt \
  --cert=/etc/kubernetes/pki/etcd/server.crt \
  --key=/etc/kubernetes/pki/etcd/server.key \
  snapshot save {{.dir}}/etcd-snapshot.db
sudo etcdutl snapshot status {{.dir}}/etcd-snapshot.db -w table
# the hostPath of the etcd-data volume (normally /var/lib/etcd)
awk '/hostPath:/{getline; if ($2 ~ /^\/var\/lib\/etcd/) {print $2; exit}}' /etc/kubernetes/manifests/etcd.yaml > {{.dir}}/data-dir
cat {{.dir}}/data-dir
