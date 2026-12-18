Production needs more capacity and a newer image.

Change the prod overlay so `api` runs **4** replicas of `{{.IMG_NGINX}}`, and apply it. Don't change the
files in `base`.
