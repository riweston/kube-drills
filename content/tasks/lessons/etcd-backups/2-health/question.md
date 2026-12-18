`etcdctl` needs the endpoint and the three TLS files you just found on every call.

1. Write the output of `etcdctl endpoint health` to `{{.dir}}/health`.
2. Write the output of `etcdctl member list` to `{{.dir}}/members`.
