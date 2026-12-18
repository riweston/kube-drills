1. Upgrade `web` with `image.tag=does-not-exist`, keeping the other values. Its new Pods can't pull the image.
2. Roll `web` back to revision 2.

**Done when:** `web` has 2 ready Pods on `{{.IMG_NGINX}}` again.
