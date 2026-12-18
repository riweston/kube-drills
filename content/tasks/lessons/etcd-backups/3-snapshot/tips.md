- `etcdctl ... snapshot save <file>`, with the same flags as before.
- `etcdutl` works on files, not the running server, so it needs no flags: `etcdutl snapshot status <file> -w table`.
- To restore you'd use `etcdutl snapshot restore` into a new data dir, then point the etcd manifest at it.
  That's the `etcd-restore` lab after this lesson.
