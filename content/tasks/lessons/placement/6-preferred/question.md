Both disk types are fine, but nvme is better.

Keep the required rule, and add a **preferred** node affinity rule to `app` with weight `80` for `disk` In `nvme`.

The scheduler scores nodes with it, so most Pods should now land on `cka-w2`. It isn't guaranteed.
