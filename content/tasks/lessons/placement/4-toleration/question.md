`app` is meant to run on the fast node.

Add a toleration for `dedicated=fast:NoSchedule` to `app`, so its rollout finishes. Keep the taint.
