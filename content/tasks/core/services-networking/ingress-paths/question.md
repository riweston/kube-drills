In Namespace `{{.ns}}`, create Ingress `main` with IngressClass `nginx` for host `cka.local` that has:

- path `/shop` (pathType `Prefix`) to Service `shop:80`
- path `/blog` (pathType `Exact`) to Service `blog:80`
- the annotation `nginx.ingress.kubernetes.io/rewrite-target: /`
