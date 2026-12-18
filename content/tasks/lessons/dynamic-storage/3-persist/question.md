1. Delete Pod `writer`.
2. Create Pod `reader` in `lesson-dyn` (image `{{.IMG_BUSYBOX}}`, command `sleep 1d`) that mounts `data` at `/data`.

**Done when:** `kubectl -n lesson-dyn exec reader -- cat /data/hello` prints `hello`.
