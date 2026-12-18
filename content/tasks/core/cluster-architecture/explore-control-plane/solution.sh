# 1. staticPodPath in the kubelet config
grep staticPodPath /var/lib/kubelet/config.yaml          # staticPodPath: /etc/kubernetes/manifests
echo /etc/kubernetes/manifests > {{.dir}}/static-pods
# 2. the etcd static Pod's image
k -n kube-system get pod -l component=etcd -o jsonpath='{.items[0].spec.containers[0].image}' | cut -d: -f2 > {{.dir}}/etcd-version
# 3. the API server flag
grep -o -- '--service-cluster-ip-range=[^ ]*' /etc/kubernetes/manifests/kube-apiserver.yaml | cut -d= -f2 > {{.dir}}/service-cidr
# 4. the --config flag in the kubelet's systemd drop-in (ssh cka-w1; systemctl cat kubelet)
echo /var/lib/kubelet/config.yaml > {{.dir}}/kubelet-config
