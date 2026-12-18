Nodes don't belong to a Namespace, so a Role can't cover them.

1. Create ClusterRole `node-reader` that allows `get`, `list` and `watch` on nodes.
2. Create ClusterRoleBinding `ci-bot-nodes` that binds it to `ci-bot`.
