In Namespace `wu-rbac`:

1. Create ServiceAccount `reader`.
2. Create Role `pod-reader` that allows `get`, `list` and `watch` on Pods.
3. Create RoleBinding `reader-binding` that binds the Role to `reader`.

`reader` must not get access in any other Namespace.
