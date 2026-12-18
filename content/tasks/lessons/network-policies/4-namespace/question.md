The ops team needs to reach `db` from their own Namespace, `lesson-np-ops`.

1. Label Namespace `lesson-np-ops` with `team=ops`.
2. Change `allow-to-db` so that `db` also accepts TCP 80 from any Pod in Namespaces labelled `team=ops`.

Pods in `lesson-np-other` must stay blocked.
