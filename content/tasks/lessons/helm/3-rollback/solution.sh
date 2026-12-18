helm -n lesson-helm upgrade web cka/webapp --version 0.2.0 --reuse-values --set image.tag=does-not-exist
helm -n lesson-helm history web
helm -n lesson-helm rollback web 2
k -n lesson-helm rollout status deploy web
