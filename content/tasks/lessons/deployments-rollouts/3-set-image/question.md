A new nginx release is out.

1. Update `web`'s container `nginx` to image `{{.IMG_NGINX}}`.
2. Annotate `web` with `kubernetes.io/change-cause="upgrade to 1.27"`.

**Done when:** `kubectl -n lesson-deploy rollout status deploy web` reports success.
