1. Create PriorityClass `top-tier` with a value **exactly one less** than the highest existing
   user-defined PriorityClass (ignore the `system-*` ones).
2. Change Deployment `batch` in Namespace `m1-prio` to use it.
