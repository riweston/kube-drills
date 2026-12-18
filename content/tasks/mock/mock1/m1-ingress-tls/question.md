In Namespace `m1-ing`:

1. Create TLS Secret `portal-tls` from `{{.dir}}/tls.crt` and `{{.dir}}/tls.key`.
2. Create Ingress `portal` (class `nginx`) for host `portal.cka.local` that uses that Secret for TLS
   and routes (pathType `Prefix`):
   - `/` to Service `ui:80`
   - `/api` to Service `api:8080`
