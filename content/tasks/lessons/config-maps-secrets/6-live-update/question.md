`app` gets `APP_COLOR` twice: as an environment variable and as the file `/etc/app/APP_COLOR`.

1. Change `APP_COLOR` in `app-config` to `green`. Don't restart `app`.
2. Write what `printenv APP_COLOR` shows inside `app` now to `{{.dir}}/env`.
3. Write what `/etc/app/APP_COLOR` holds to `{{.dir}}/file`, once it has caught up. That can take up to a minute.
