A new worker will join the cluster later. It needs a bootstrap token, and the hash of the cluster's
CA so it can trust the API server.

Write a `kubeadm join` command that uses a **new** token to `{{.dir}}/join.sh`.
