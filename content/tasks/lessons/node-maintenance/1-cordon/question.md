Node `cka-w2` needs maintenance. Deployment `web` in Namespace `lesson-nodes` runs 2 replicas spread
over the workers. In this lesson you'll take `cka-w2` out of service and put it back, without `web`
ever losing capacity.

1. Mark `cka-w2` unschedulable with `kubectl cordon`, so nothing new lands on it.
2. Scale `web` to 4 replicas.

The new Pods all go to `cka-w1`. The ones already on `cka-w2` keep running: cordoning doesn't move anything.
