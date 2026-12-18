Deployment `audit` in Namespace `m1-side` writes `/var/log/audit/events.log`.

Add a **native sidecar** to `audit` that starts before the main container and keeps running. Give it:

- name `audit-tail`, image `{{.IMG_BUSYBOX}}`
- a command that streams that file to its stdout (`tail -F`)
- an `emptyDir` volume named `audit-logs`, shared with the main container, holding the directory
