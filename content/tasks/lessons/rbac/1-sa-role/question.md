RBAC has three parts: a **ServiceAccount** (who), a **Role** (what's allowed), and a **RoleBinding**
(joining the two). In this lesson you'll build up one ServiceAccount's access.

In Namespace `lesson-rbac`:

1. Create ServiceAccount `ci-bot`.
2. Create Role `ci-bot-role` that allows `get`, `list` and `watch` on Pods.
3. Create RoleBinding `ci-bot-rb` that binds `ci-bot-role` to `ci-bot`.

**Done when:** `kubectl auth can-i list pods -n lesson-rbac --as system:serviceaccount:lesson-rbac:ci-bot` says `yes`.
