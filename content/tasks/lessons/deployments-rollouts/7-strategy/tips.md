- The fields are under `spec.strategy.rollingUpdate`: `k explain deploy.spec.strategy.rollingUpdate`.
- `maxUnavailable: 0` means an old Pod only goes once a new one is ready. `maxSurge: 1` allows one
  extra Pod while that happens.
- Use numbers, not strings: `"1"` would be read differently from `1`.
