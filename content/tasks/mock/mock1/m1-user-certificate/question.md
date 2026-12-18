1. Create a key and certificate for user `ops-bob` (group `ops`), signed by the cluster CA through
   CertificateSigningRequest `ops-bob`. Write them to `{{.dir}}/bob.key` and `{{.dir}}/bob.crt`.
2. Create ClusterRole `node-reader` (get, list and watch nodes), and bind it to the **group** `ops`
   with ClusterRoleBinding `ops-bob-node-reader`.
3. Create the kubeconfig `{{.dir}}/kubeconfig` for `ops-bob`, with its current context set, that can
   list nodes.
