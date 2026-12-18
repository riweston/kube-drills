- A rolling update only takes down an old Pod once a new one is ready. The new Pods never get ready, so
  most of the old ones keep serving. How many may go is `maxUnavailable` (25% of 4 here, so 1).
- `k get deploy web` shows READY. `k get pod` shows the new Pods stuck in `ImagePullBackOff`.
- `k rollout undo deploy web` goes back one revision.
