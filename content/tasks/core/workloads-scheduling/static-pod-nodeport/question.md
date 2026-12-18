1. Create a **static Pod** `{{.name}}` on node `cka-w1` in Namespace `default` with:
   - image `{{.IMG_NGINX}}`
   - label `tier=static`
   - CPU request `10m`
2. Create NodePort Service `{{.name}}-svc` in Namespace `default` for it, with port `80` and
   nodePort `{{.port}}`.

**Done when:** `curl http://cka-w1:{{.port}}` from `cka-cp` returns the nginx page.
