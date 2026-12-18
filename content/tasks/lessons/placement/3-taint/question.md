A taint lets a node turn Pods away unless they say they can cope.

1. Add the taint `dedicated=fast:NoSchedule` to `cka-w1`.
2. Roll `app` out again with `kubectl -n lesson-sched rollout restart deploy app`. Its new Pod can't be scheduled.
3. Write the scheduler's message for that Pod to `{{.dir}}/reason`.

The old Pods keep running: `NoSchedule` only affects new ones.
