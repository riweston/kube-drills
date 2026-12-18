1. Write the expiration info of all cluster certificates, as `kubeadm` reports it, to `{{.dir}}/expiration`.
2. Write the **Not After** date of the kube-apiserver serving certificate, as `openssl` reports it, to
   `{{.dir}}/apiserver-expiry`.
3. Renew **only** the apiserver certificate, and make sure kube-apiserver is serving the new one.
