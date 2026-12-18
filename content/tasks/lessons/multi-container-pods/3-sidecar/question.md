A helper should keep adding to the page while nginx serves it.

Add a second container `ticker` to `site` (image `{{.IMG_BUSYBOX}}`) that mounts `html` at `/html` and runs
`sh -c 'while true; do date >> /html/ticks.txt; sleep 2; done'`.

**Done when:** `kubectl -n lesson-pods exec deploy/site -c web -- cat /usr/share/nginx/html/ticks.txt` shows timestamps.
