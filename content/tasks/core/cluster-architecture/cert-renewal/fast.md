- **Everything is a kubeadm subcommand.** `sudo kubeadm certs -h` lists them:
  `sudo kubeadm certs check-expiration > {{.dir}}/expiration`
  `sudo kubeadm certs renew apiserver`
- **openssl:** `sudo openssl x509 -in /etc/kubernetes/pki/apiserver.crt -noout -enddate`
- **Make the apiserver load it.** A static Pod only restarts if its container does:
  `sudo crictl ps | grep apiserver`, then `sudo crictl stop <id>`.
- **Docs:** search **Certificate Management with kubeadm** and Cmd+F `check-expiration`.
