Deployment `logger-app` in Namespace `{{.ns}}` writes logs to `/var/log/app/app.log` inside
its container.

Add a **native sidecar** to `logger-app`: an init container that keeps running. Give it:

- name `log-shipper`, image `{{.IMG_BUSYBOX}}`
- command `tail -F /var/log/app/app.log`
- an `emptyDir` volume named `logs`, shared with the app container and mounted at `/var/log/app` in both

**Done when:** `kubectl -n {{.ns}} logs deploy/logger-app -c log-shipper` shows the ticks.
