- **One command.** `k create ingress -h` has every piece. In a `--rule`, a trailing `*` means `Prefix`, and no `*` means `Exact`:
  ```
  k -n {{.ns}} create ingress main --class=nginx --rule="cka.local/shop*=shop:80" --rule="cka.local/blog=blog:80" --annotation=nginx.ingress.kubernetes.io/rewrite-target=/
  ```
- **Check:** `k -n {{.ns}} describe ingress main`
