The app is retired.

1. Delete Deployment `log-writer`, then PVC `pvc-logs`.
2. Write `pv-logs`'s status to `{{.dir}}/status`.

The volume isn't deleted, because its reclaim policy is `Retain`. The data stays too.
