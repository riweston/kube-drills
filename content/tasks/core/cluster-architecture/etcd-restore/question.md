Someone deleted ConfigMap `marker` in Namespace `etcd-lab`. A snapshot taken before that
is at `{{.dir}}/snapshot.db`.

1. Restore etcd from that snapshot into the **new** data directory `/var/lib/etcd-restore-{{.nonce}}`.
2. Make the etcd static Pod run from that directory.

**Done when:** the cluster is healthy and ConfigMap `marker` is back.
