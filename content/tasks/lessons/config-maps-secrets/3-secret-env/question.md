`app` also needs a database password, which shouldn't live in a ConfigMap.

1. Create Secret `db-creds` with `PASSWORD=s3cr3t`.
2. Add the environment variable `DB_PASSWORD` to `app`, from the key `PASSWORD` of `db-creds`.

**Done when:** `kubectl -n lesson-config exec deploy/app -- printenv DB_PASSWORD` prints `s3cr3t`.
