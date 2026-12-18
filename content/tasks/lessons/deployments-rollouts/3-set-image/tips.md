- `k set image -h` shows the `<container>=<image>` form.
- Changing the Pod template creates a new ReplicaSet and moves Pods over to it a few at a time.
  `k get rs -w` shows it happen.
- The change-cause annotation is what `k rollout history` prints in its CHANGE-CAUSE column.
