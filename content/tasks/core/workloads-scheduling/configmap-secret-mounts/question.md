In Namespace `{{.ns}}`:

1. Create ConfigMap `app-config` with `APP_MODE=production` and `APP_PORT=8080`.
2. Create Secret `app-secret` with `DB_PASSWORD=s3cr3t`.
3. Create Pod `app` (image `{{.IMG_BUSYBOX}}`, command `sleep 1d`) that:
   - gets **every** key of `app-config` as an environment variable
   - gets the environment variable `DB_PASSWORD` from `app-secret`
   - mounts `app-config` **read-only** at `/etc/app`
   - mounts `app-secret` at `/etc/secret` with file mode `0400`
