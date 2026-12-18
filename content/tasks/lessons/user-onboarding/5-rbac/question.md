Create RoleBinding `sam-view` in `lesson-users` that gives User `sam` the ClusterRole `view`.

**Done when:** `KUBECONFIG=/opt/course/lesson-users/kubeconfig kubectl get pods` works, and the same with `-n default` is `Forbidden`.
