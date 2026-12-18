- **Backup:** `k -n kube-system get cm coredns -o jsonpath='{.data.Corefile}' > {{.dir}}/Corefile.bak`
- **Edit:** `k -n kube-system edit cm coredns` and add this above the `kubernetes` line:
  ```
  hosts {
     {{.ip}} {{.host}}.cka.internal
     fallthrough
  }
  ```
  Without `fallthrough`, every other name breaks.
- **Reload:** `k -n kube-system rollout restart deploy coredns`
- **DNS IP:** `k -n kube-system get svc kube-dns`
- **Check:** `k run t --rm -it --image={{.IMG_BUSYBOX}} -- nslookup {{.host}}.cka.internal`
