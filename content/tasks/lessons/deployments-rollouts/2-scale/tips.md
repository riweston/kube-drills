- `k scale -h`.
- Scaling doesn't create a new revision: the ReplicaSet stays the same, it just gets more Pods.
  Compare `k get rs` before and after.
