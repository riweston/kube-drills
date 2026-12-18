A `Released` volume can't be bound again. It still remembers its old claim.

1. Remove the old claim from `pv-logs` so it becomes `Available`.
2. Create PVC `pvc-archive` in `lesson-pv` (`500Mi`, `ReadWriteOnce`, class `manual`).

**Done when:** `pvc-archive` is `Bound` to `pv-logs`.
