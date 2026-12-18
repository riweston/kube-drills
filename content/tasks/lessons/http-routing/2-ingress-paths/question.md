Let users try the new version at `/v2`.

1. Add a path `/v2` (pathType `Prefix`) to Ingress `web` that goes to Service `web-v2` on port 80.
2. Add the annotation `nginx.ingress.kubernetes.io/rewrite-target: /`, so `web-v2` sees `/` rather than `/v2`.
