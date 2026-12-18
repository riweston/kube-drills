Someone pushes a typo to production. You'll do it yourself to see what happens.

1. Update `web` to image `nginx:1.99-bogus`. Its new Pods can't pull the image.
2. Write how many of `web`'s replicas are still ready to `{{.dir}}/ready`.
3. Roll `web` back to the revision before.

**Done when:** `web` has 4 ready replicas on `{{.IMG_NGINX}}`.
