Maintenance is done.

1. Make `cka-w2` schedulable again.
2. Roll `web` out again with `kubectl rollout restart`, so its Pods spread over both workers again.

Uncordoning alone doesn't move anything back: the scheduler only places new Pods.
