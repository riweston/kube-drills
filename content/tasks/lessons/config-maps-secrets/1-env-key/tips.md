- `k create configmap -h` shows `--from-literal`. Use it once per key.
- `k -n lesson-config edit deploy app`, then under the container add:
  `env: [{name: MODE, valueFrom: {configMapKeyRef: {name: app-config, key: APP_MODE}}}]`
- `k explain deploy.spec.template.spec.containers.env.valueFrom` lists the sources.
- Editing the Pod template rolls out new Pods. `k rollout status deploy app` waits for them.
