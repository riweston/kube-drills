`app` reads one key of `app-config` so far.

Make `app` load **every** key of `app-config` as an environment variable, without listing the keys one
by one. Keep `MODE`.

**Done when:** `kubectl -n lesson-config exec deploy/app -- printenv APP_COLOR` prints `blue`.
