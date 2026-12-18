ls /etc/cni/net.d/                                       # 10-calico.conflist
k -n kube-system get cm kubeadm-config -o yaml | grep -E 'podSubnet|serviceSubnet'
grep -i containerRuntimeEndpoint /var/lib/kubelet/config.yaml || cat /var/lib/kubelet/kubeadm-flags.env
k -n kube-system logs ds/kube-proxy | grep -i proxier | head -1 || true    # "Using iptables Proxier"
POD=$(k -n kube-system get cm kubeadm-config -o jsonpath='{.data.ClusterConfiguration}' | awk '/podSubnet/{print $2}')
SVC=$(k -n kube-system get cm kubeadm-config -o jsonpath='{.data.ClusterConfiguration}' | awk '/serviceSubnet/{print $2}')
cat > {{.dir}}/answers <<EOF
cni=calico
cni-config=/etc/cni/net.d/10-calico.conflist
pod-cidr=$POD
service-cidr=$SVC
cri-socket=unix:///run/containerd/containerd.sock
proxy-mode=iptables
EOF
