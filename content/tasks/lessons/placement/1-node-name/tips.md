- `nodeName` sits in the Pod spec, next to `containers`.
- It skips the scheduler entirely: the kubelet on that node just runs the Pod. Taints and resources
  aren't checked, so it's rarely what you want, but it's the simplest.
- `k -n lesson-sched get pod -o wide` shows the NODE column.
