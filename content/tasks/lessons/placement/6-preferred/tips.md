- `preferredDuringSchedulingIgnoredDuringExecution` sits next to the required rule under `nodeAffinity`.
- Each entry has a `weight` (1–100) and a `preference`, which holds `matchExpressions` directly. There's
  no `nodeSelectorTerms` here.
- "IgnoredDuringExecution": changing labels later never moves a running Pod.
