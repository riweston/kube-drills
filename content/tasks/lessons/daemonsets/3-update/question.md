A DaemonSet updates like a Deployment: it replaces Pods a node at a time.

Give `log-agent`'s container requests of `cpu=5m` and `memory=10Mi`.

**Done when:** `kubectl -n lesson-ds rollout status ds log-agent` reports success.
