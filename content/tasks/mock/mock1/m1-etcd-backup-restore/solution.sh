E="--endpoints=https://127.0.0.1:2379 --cacert=/etc/kubernetes/pki/etcd/ca.crt --cert=/etc/kubernetes/pki/etcd/server.crt --key=/etc/kubernetes/pki/etcd/server.key"
sudo etcdctl $E snapshot save {{.dir}}/backup.db
# --bump-revision/--mark-compacted: watchers (CoreDNS, kube-proxy, controllers) remember
# revisions newer than the snapshot; bumping forces them to relist instead of going stale
sudo etcdutl snapshot restore {{.dir}}/provided.db --data-dir /var/lib/etcd-m1-{{.nonce}} \
  --bump-revision 1000000000 --mark-compacted
sudo sed -i -E 's#^( *)path: /var/lib/etcd[^ ]*$#\1path: /var/lib/etcd-m1-{{.nonce}}#' /etc/kubernetes/manifests/etcd.yaml
sleep 20
for i in $(seq 60); do kubectl get --raw=/readyz >/dev/null 2>&1 && break; sleep 3; done
# after a restore, restart the control plane so it drops caches built on the old etcd state
for c in kube-apiserver kube-controller-manager kube-scheduler; do id=$(sudo crictl ps --name $c -q); [ -n "$id" ] && sudo crictl stop $id >/dev/null; done; true
sleep 15
for i in $(seq 60); do kubectl get --raw=/readyz >/dev/null 2>&1 && break; sleep 3; done
