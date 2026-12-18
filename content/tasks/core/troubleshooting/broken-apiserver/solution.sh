sudo crictl ps -a --name kube-apiserver || true      # exited / restarting
sudo bash -c 'tail -n 3 /var/log/pods/kube-system_kube-apiserver-*/kube-apiserver/*.log' || true
#   "unknown flag: --enable-admission-plugin"   (the real flag is --enable-admission-plugins)
#   then: dial tcp 127.0.0.1:2380 … (2380 is etcd's *peer* port; clients use 2379)
m=/etc/kubernetes/manifests/kube-apiserver.yaml
sudo sed -i '/--enable-admission-plugin=/d' $m
sudo sed -i 's#--etcd-servers=https://127.0.0.1:2380#--etcd-servers=https://127.0.0.1:2379#' $m
sleep 20
for i in $(seq 60); do kubectl get --raw=/readyz >/dev/null 2>&1 && break; sleep 3; done
