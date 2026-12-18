- `-k` works with `delete` as it does with `apply`: it builds the kustomization and deletes what it
  would create.
- Only the current ConfigMap is part of the build, so older `api-config-<hash>` copies stay. Delete them
  by hand if you want them gone.
