- There's no `k create daemonset`. Generate a Deployment with `--dry-run=client -o yaml`, change `kind`
  to `DaemonSet` and delete `replicas`, `strategy` and `status`.
- `k -n lesson-ds get pod -o wide` shows which node each Pod is on.
