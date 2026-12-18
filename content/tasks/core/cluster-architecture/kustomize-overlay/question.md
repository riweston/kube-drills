A Kustomize app lives in `{{.dir}}`: a base, and a prod overlay in `{{.dir}}/overlays/prod`.

1. Fix the prod overlay: `kubectl kustomize {{.dir}}/overlays/prod` fails.
2. Change the overlay so everything goes into Namespace `{{.ns}}` and `api` runs `{{.IMG_NGINX}}`.
3. Apply the overlay.

Don't change the files in `base`.
