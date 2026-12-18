ConfigMap `app-settings` in Namespace `m1-etcd` was deleted by mistake.

1. Take a backup of etcd and save it to `{{.dir}}/backup.db`.
2. Restore etcd from the snapshot `{{.dir}}/provided.db` into the data directory
   `/var/lib/etcd-m1-{{.nonce}}`.
3. Make the running etcd use that directory.
