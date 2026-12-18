- **The docs walk the whole thing.** Search **Certificates and Certificate Signing Requests** and Cmd+F `Normal user`. It covers the openssl key and CSR, the CertificateSigningRequest YAML, approving, and getting the cert out. Copy each block and swap in `{{.user}}`.
- **Approve:** `k certificate approve {{.user}}`
- **Kubeconfig:**
  Start from the admin one with `k config view --raw --minify > kubeconfig`. Then use `k config --kubeconfig kubeconfig ...`. The example for each subcommand is in its `-h`:
  `set-credentials` (`--embed-certs`), `set-context`, `use-context`, `delete-user`, `delete-context`.
- **Access:** `k -n {{.ns}} create rolebinding {{.user}}-view --clusterrole=view --user={{.user}}`
- **Check:** `k --kubeconfig {{.dir}}/kubeconfig get pods`
