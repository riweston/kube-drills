- Build it with `kubectl config set-cluster`, `set-credentials`, `set-context` and `use-context`, each
  with `--kubeconfig=<file>` (or `export KUBECONFIG=<file>` first).
- `--embed-certs` puts the file contents in, rather than paths.
- The server: `kubectl config view --minify -o jsonpath='{.clusters[0].cluster.server}'`. The CA: `/etc/kubernetes/pki/ca.crt`.
