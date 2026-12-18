If the cluster runs short, `api` should be among the last things evicted.

1. Create PriorityClass `lesson-high` with value `100000`. It must **not** be the global default.
2. Make Deployment `api` use it.

**Done when:** `api`'s Pods run with priority `100000`.
