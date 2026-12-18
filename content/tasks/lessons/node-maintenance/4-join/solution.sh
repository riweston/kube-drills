kubeadm token create --print-join-command > {{.dir}}/join.sh
cat {{.dir}}/join.sh
kubeadm token list
