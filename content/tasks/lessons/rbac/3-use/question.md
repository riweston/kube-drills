A Pod gets its ServiceAccount's permissions through a token that's mounted into it.

Create Pod `bot` in `lesson-rbac` (image `{{.IMG_BUSYBOX}}`, command `sleep 1d`) that runs as ServiceAccount `ci-bot`.

**Done when:** `kubectl -n lesson-rbac exec bot -- ls /var/run/secrets/kubernetes.io/serviceaccount` lists `token`.
