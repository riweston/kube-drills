Not everyone who deploys to `lesson-resources` will remember to set resources.

1. Create LimitRange `defaults` that gives every container:
   - a default request of `cpu=50m`, `memory=32Mi`
   - a default limit of `cpu=100m`, `memory=64Mi`
2. Create Pod `scratch` (image `{{.IMG_BUSYBOX}}`, command `sleep 1d`) with **no** resources set.

**Done when:** `kubectl -n lesson-resources get pod scratch -o yaml` shows the defaults under `resources`.
