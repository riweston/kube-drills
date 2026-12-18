k -n m1-cm get deploy,rs          # no ReplicaSet: the controller-manager isn't working
k -n kube-system get pod | grep controller-manager || true
k -n kube-system describe pod kube-controller-manager-cka-cp | grep -i -A2 'exec\|error' || true   # "kube-controller-manegar": not found
sudo sed -i 's#^    - kube-controller-manegar$#    - kube-controller-manager#' /etc/kubernetes/manifests/kube-controller-manager.yaml
