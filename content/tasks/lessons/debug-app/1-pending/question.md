Deployment `shop` in Namespace `lesson-debug` doesn't work, and nor does its Service. Several things
are wrong. Each step fixes one, and each fix reveals the next.

Its Pods are `Pending`. Its author meant to request 50 millicores of CPU.

1. Write the scheduler's reason for not placing them to `{{.dir}}/reason`.
2. Fix `shop` so its Pods get scheduled.

They won't run yet: that's the next step.
