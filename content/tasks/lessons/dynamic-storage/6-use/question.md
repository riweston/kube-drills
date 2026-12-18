1. Create PVC `archive` in `lesson-dyn`: `200Mi`, `ReadWriteOnce`, again **without** a `storageClassName`.
2. Create Pod `archiver` (image `{{.IMG_BUSYBOX}}`, command `sleep 1d`) that mounts `archive` at `/archive`.

`archive` gets `bulk` this time. `data` keeps `local-path`: changing the default only affects new claims.
