Everything the cluster knows is stored in etcd, which runs as a static Pod on `cka-cp`. In this lesson
you'll back it up. First, find out how to reach it.

1. Write etcd's client URL on `127.0.0.1` to `{{.dir}}/endpoint`.
2. Write the paths of the CA certificate, the server certificate and the server key etcd uses, one per
   line in that order, to `{{.dir}}/tls`.
3. Write the directory on the host where etcd keeps its data to `{{.dir}}/data-dir`.
