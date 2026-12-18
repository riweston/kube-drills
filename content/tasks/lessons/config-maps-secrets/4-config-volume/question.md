Some programs read their settings from files rather than environment variables.

Mount `app-config` **read-only** at `/etc/app` in `app`, so each key becomes a file.

**Done when:** `kubectl -n lesson-config exec deploy/app -- cat /etc/app/APP_MODE` prints `dev`.
