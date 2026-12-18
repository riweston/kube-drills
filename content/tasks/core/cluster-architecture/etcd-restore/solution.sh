# etcd 3.6: restore lives in etcdutl (etcdctl snapshot restore is gone)
# --bump-revision/--mark-compacted: watchers (CoreDNS, kube-proxy, controllers) remember
# revisions newer than the snapshot; bumping forces them to relist instead of going stale
sudo etcdutl snapshot restore {{.dir}}/snapshot.db --data-dir /var/lib/etcd-restore-{{.nonce}} \
  --bump-revision 1000000000 --mark-compacted
# point the etcd-data hostPath at the new dir; --data-dir inside the container stays /var/lib/etcd
sudo sed -i -E 's#^( *)path: /var/lib/etcd[^ ]*$#\1path: /var/lib/etcd-restore-{{.nonce}}#' /etc/kubernetes/manifests/etcd.yaml
grep -n 'etcd-restore-{{.nonce}}' /etc/kubernetes/manifests/etcd.yaml
sleep 20
for i in $(seq 60); do kubectl get --raw=/readyz >/dev/null 2>&1 && break; sleep 3; done
# after a restore, restart the control plane so it drops caches built on the old etcd state
for c in kube-apiserver kube-controller-manager kube-scheduler; do id=$(sudo crictl ps --name $c -q); [ -n "$id" ] && sudo crictl stop $id >/dev/null; done; true
sleep 15
for i in $(seq 60); do kubectl get --raw=/readyz >/dev/null 2>&1 && break; sleep 3; done
k -n etcd-lab get cm
