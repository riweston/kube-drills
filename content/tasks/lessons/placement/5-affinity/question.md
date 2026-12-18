A nodeSelector can only match exact labels. Node affinity can say "any of these".

1. Label `cka-w2` with `disk=nvme`.
2. In `app`, replace the nodeSelector with **required** node affinity: `disk` In `ssd`, `nvme`.
3. Scale `app` to 4 replicas.

**Done when:** `app`'s Pods run on both workers.
