Deployment `{{.app}}` in Namespace `{{.ns}}` has a stuck rollout.

1. Write the revision number that ran image `{{.IMG_NGINX_OLD}}` to `{{.dir}}/revision`.
2. Roll `{{.app}}` back to that revision.
3. Set its update strategy to `maxSurge=1`, `maxUnavailable=0`.
4. Annotate it with `kubernetes.io/change-cause="rollback to 1.26"`.

**Done when:** all 3 replicas are ready.
