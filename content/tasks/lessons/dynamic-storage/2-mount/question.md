`local-path` uses `WaitForFirstConsumer`: it only creates the volume once a Pod needs it, on that
Pod's node.

Create Pod `writer` in `lesson-dyn` (image `{{.IMG_BUSYBOX}}`) that mounts `data` at `/data` and runs
`sh -c 'echo hello > /data/hello; sleep 1d'`.

**Done when:** `data` is `Bound` and `/data/hello` holds `hello`.
