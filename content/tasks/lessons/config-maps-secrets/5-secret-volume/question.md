Only the app's own user should be able to read the password file.

Mount `db-creds` at `/etc/db` in `app` with file mode `0400`. Keep the mount at `/etc/app`.

**Done when:** `kubectl -n lesson-config exec deploy/app -- ls -lL /etc/db` shows `-r--------`.
