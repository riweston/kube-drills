Create CertificateSigningRequest `sam` from `/opt/course/lesson-users/sam.csr` with:

- signer `kubernetes.io/kube-apiserver-client`
- usage `client auth`
- `expirationSeconds: 86400`

Don't approve it yet. `kubectl get csr` shows it `Pending`.
