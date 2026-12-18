The team gets a fixed share of the cluster.

1. Create ResourceQuota `team-quota` in `lesson-resources` with `pods=5`, `requests.cpu=500m` and
   `requests.memory=512Mi`.
2. Write the `requests.cpu` value the Namespace uses now (the **Used** figure, in the same units
   `kubectl describe quota` shows) to `{{.dir}}/cpu-used`. Write only the value, not the whole output.
