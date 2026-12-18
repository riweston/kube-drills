Deployment `app` in Namespace `lesson-config` runs a container that just sleeps. In this lesson you'll
feed it settings, one step at a time.

1. Create ConfigMap `app-config` with `APP_MODE=dev` and `APP_COLOR=blue`.
2. Add the environment variable `MODE` to `app`'s container, taking its value from the key
   `APP_MODE` of `app-config`.

**Done when:** `kubectl -n lesson-config exec deploy/app -- printenv MODE` prints `dev`.
