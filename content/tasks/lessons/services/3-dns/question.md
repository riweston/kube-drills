Inside its own Namespace, `backend-svc` is enough. From anywhere else, Pods need more of the name.

1. Write the fully-qualified DNS name of `backend-svc` to `{{.dir}}/fqdn`.
2. Write its ClusterIP to `{{.dir}}/ip`.
