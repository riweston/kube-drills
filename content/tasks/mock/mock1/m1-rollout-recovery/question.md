The last rollout of Deployment `payments` in Namespace `m1-roll` is failing.

1. Write the number of the failing revision to `{{.dir}}/bad-revision`.
2. Roll back to the previous working revision.
3. Configure the Deployment to keep only **5** old ReplicaSets, and to report a stuck rollout
   as failed after **120 seconds**.
