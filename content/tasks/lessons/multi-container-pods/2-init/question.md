The page should be in place before nginx starts.

Add an init container `setup` to `site` (image `{{.IMG_BUSYBOX}}`) that mounts `html` at `/work` and runs
`sh -c 'echo hello from init > /work/index.html'`.

**Done when:** `kubectl -n lesson-pods exec deploy/site -c web -- cat /usr/share/nginx/html/index.html` prints `hello from init`.
