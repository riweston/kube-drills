The Pods are scheduled now, but they don't start.

1. Write the STATUS `kubectl get pod` shows for them to `{{.dir}}/status`.
2. Fix `shop` so it runs `{{.IMG_NGINX}}`.

They'll be `Running` but not Ready. That's the next step.
