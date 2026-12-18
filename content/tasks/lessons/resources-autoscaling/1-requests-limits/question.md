Deployment `api` in Namespace `lesson-resources` runs nginx with no resource settings. In this lesson
you'll size it, autoscale it, and put limits around the Namespace.

Set `api`'s container to request `cpu=100m`, `memory=64Mi`, with limits of `cpu=200m`, `memory=128Mi`.
