- **Find the error:** `k kustomize {{.dir}}/overlays/prod`. The `resources:` path is relative to the overlay's
  directory, so the base is `../../base`.
- **Docs:** search **Kustomize** (page "Declarative Management of Kubernetes Objects Using Kustomize").
  Cmd+F `images:` for the image block and `namespace:` for the Namespace.
- **Image name:** match `name:` in `images:` to the image name in the base, without the tag. `grep image: -r {{.dir}}/base`
- **Preview, then apply:** `k kustomize {{.dir}}/overlays/prod`, then `k apply -k` on the same path.
