- **Docs:** search **Storage Classes** and Cmd+F `is-default-class` for the annotation. On the same page, Cmd+F `volumeBindingMode` gives an example to copy.
- **Un-default the old one** by copying the annotation key from the docs:
  `k annotate sc local-path storageclass.kubernetes.io/is-default-class=false --overwrite`
- **PVC and Pod:** Cmd+F `claimName` on **Configure a Pod to Use a PersistentVolume for Storage**.
- **Check:** `k get sc`. Only `fast-local` should say `(default)`.
