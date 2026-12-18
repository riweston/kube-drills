1. On `cka-w1`, create a **static Pod** `static-cache` with:
   - Namespace `default`, image `{{.IMG_NGINX}}`
   - label `app=static-cache`
   - requests of `10m` CPU and `20Mi` memory
2. Create ClusterIP Service `static-cache` in Namespace `default` on port 80 for it.

**Done when:** Pods in the cluster can reach `http://static-cache.default`.
