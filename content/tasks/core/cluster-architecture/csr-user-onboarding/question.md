Onboard a new user, `{{.user}}`. Work in `{{.dir}}/`.

1. Generate a private key `{{.dir}}/{{.user}}.key` and a certificate signing request with `CN={{.user}}`.
2. Create CertificateSigningRequest `{{.user}}` with:
   - signer `kubernetes.io/kube-apiserver-client`
   - usage `client auth`
   - `expirationSeconds: 86400`
3. Approve it and write the signed certificate to `{{.dir}}/{{.user}}.crt`.
4. Create the kubeconfig `{{.dir}}/kubeconfig` with:
   - the cluster settings copied from the admin kubeconfig
   - user `{{.user}}`, with the certificate and key embedded
   - context `{{.user}}` (default Namespace `{{.ns}}`), set as the current context
   - **no** admin credentials
5. Create RoleBinding `{{.user}}-view` so that `{{.user}}` can view everything in Namespace `{{.ns}}`
   (ClusterRole `view`), and nothing outside it.
