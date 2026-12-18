- In `k edit`, cut the whole `ticker` entry from `containers` and paste it under `initContainers`, after `setup`.
- Then add `restartPolicy: Always` to it. That one field is what makes it a sidecar instead of a
  run-to-completion init container.
- `k explain pod.spec.initContainers.restartPolicy`
