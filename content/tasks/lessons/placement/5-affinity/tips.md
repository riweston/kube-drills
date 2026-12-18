- The path is long: `affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[]`.
  Copy it from the docs rather than typing it.
- The toleration from the last step still matters: without it `cka-w1` is off limits.
- The scheduler spreads replicas across matching nodes, so 4 Pods land on both.
