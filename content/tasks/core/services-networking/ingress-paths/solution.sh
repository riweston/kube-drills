# "path*" → Prefix, "path" → Exact
k -n {{.ns}} create ingress main --class=nginx \
  --rule="cka.local/shop*=shop:80" --rule="cka.local/blog=blog:80" \
  --annotation=nginx.ingress.kubernetes.io/rewrite-target=/
