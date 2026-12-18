In Namespace `wu-config`:

1. Create ConfigMap `app-config` with the key `MODE` set to `production`.
2. Create Pod `app` (image `{{.IMG_BUSYBOX}}`, command `sleep 3600`) whose environment variable `MODE` comes from that ConfigMap.
