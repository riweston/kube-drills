sudo kubeadm certs check-expiration > {{.dir}}/expiration
sudo openssl x509 -in /etc/kubernetes/pki/apiserver.crt -noout -enddate > {{.dir}}/apiserver-expiry
sudo kubeadm certs renew apiserver
# static Pods don't reload certificates: restart the kube-apiserver container
sudo crictl stop $(sudo crictl ps --name kube-apiserver -q)
sleep 10; for i in $(seq 40); do kubectl get --raw=/readyz >/dev/null 2>&1 && break; sleep 3; done
