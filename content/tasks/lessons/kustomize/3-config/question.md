`api` reads `LOG_LEVEL` from the ConfigMap the overlay generates. It's `info` now.

Change it to `debug` in the prod overlay and apply it.

**Done when:** `kubectl -n lesson-kz exec deploy/api -- printenv LOG_LEVEL` prints `debug`.
