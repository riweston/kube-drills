`ci-bot` should be able to look at, but not change, Namespace `lesson-rbac-staging`. The built-in
ClusterRole `view` already describes read-only access.

Create RoleBinding `ci-bot-view` in `lesson-rbac-staging` that gives `ci-bot` the ClusterRole `view`,
in that Namespace only.
