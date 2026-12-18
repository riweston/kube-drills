1. Take a snapshot of the running cluster's etcd and save it to `{{.dir}}/etcd-snapshot.db`.
   Use the TLS files the etcd static Pod itself uses.
2. Write the data directory the etcd Pod uses on the host to `{{.dir}}/data-dir`.
