sudo sed -i 's#/v{{.K8S_VERSION}}/#/v{{.K8S_NEXT}}/#' /etc/apt/sources.list.d/kubernetes.list
sudo apt-get update && apt-cache madison kubeadm | head -3
V=$(apt-cache madison kubeadm | awk '{print $3; exit}')          # latest {{.K8S_NEXT}}.x
sudo apt-mark unhold kubeadm && sudo apt-get install -y kubeadm=$V && sudo apt-mark hold kubeadm
sudo kubeadm upgrade plan
sudo kubeadm upgrade apply -y v${V%%-*}
k drain cka-cp --ignore-daemonsets --delete-emptydir-data
sudo apt-mark unhold kubelet kubectl && sudo apt-get install -y kubelet=$V kubectl=$V && sudo apt-mark hold kubelet kubectl
sudo systemctl daemon-reload && sudo systemctl restart kubelet
k uncordon cka-cp
