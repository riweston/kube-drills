- **Docs:** search **Network Policies**.
  Cmd+F `default-deny-ingress` gives deny-all as a ready-made block.
  The first example on the page has `podSelector`, `namespaceSelector` and `ports`.
- **Mind the dash.** Two `-` items under `from:` mean OR, which is what `allow-to-db` needs. One item holding both selectors means AND.
- **Check from a Pod:** `k -n {{.ns}} run t --rm -it --image={{.IMG_BUSYBOX}} -l app=frontend -- wget -qO- -T2 backend`
