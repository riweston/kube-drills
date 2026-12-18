mkdir -p {{.dir}}
# 1. upload certs; the key is the last line of the output
KEY=$(sudo kubeadm init phase upload-certs --upload-certs 2>/dev/null | tail -1)
echo "$KEY" > {{.dir}}/certificate-key
# 2. a fresh token + join command, extended for a control-plane node
sudo kubeadm token create --print-join-command --certificate-key "$KEY" > {{.dir}}/join-control-plane.sh
cat {{.dir}}/join-control-plane.sh        # ... --control-plane --certificate-key <KEY>
# 3. controlPlaneEndpoint from the kubeadm ClusterConfiguration
kubectl -n kube-system get cm kubeadm-config -o jsonpath='{.data.ClusterConfiguration}' | grep controlPlaneEndpoint
kubectl -n kube-system get cm kubeadm-config -o jsonpath='{.data.ClusterConfiguration}' \
  | awk '/controlPlaneEndpoint/ {print $2}' > {{.dir}}/endpoint
