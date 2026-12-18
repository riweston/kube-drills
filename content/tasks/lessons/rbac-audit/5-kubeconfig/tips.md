- `k config <cmd> --kubeconfig <file>` works on any kubeconfig without touching yours.
- `k config get-contexts -o name` prints just the names.
- A context only points at a cluster entry and a user entry by name: follow them with
  `k config view --kubeconfig <file>`.
- `config view` hides certificates. Add `--raw` to see them, then `base64 -d` and
  `openssl x509 -noout -subject`.
