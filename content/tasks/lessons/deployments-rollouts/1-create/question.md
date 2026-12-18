In this lesson you'll run one Deployment through its whole life: create it, scale it, update it, and
recover from a bad update.

In Namespace `lesson-deploy`, create Deployment `web` with image `{{.IMG_NGINX_OLD}}` and **2** replicas.
