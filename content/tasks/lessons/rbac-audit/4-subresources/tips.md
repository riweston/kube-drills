- Logs, exec and scale are **subresources**, written `<resource>/<sub>` in a rule: `pods/log`,
  `pods/exec`, `deployments/scale`. Access to `pods` or `deployments` doesn't include them.
- `kubectl logs deploy/web` first finds the Deployment's Pods, so it also needs `get` and `list` on
  `pods`, not just `get` on `pods/log`.
- `kubectl scale` reads and patches the scale subresource: `get` and `patch` on `deployments/scale`.
- Test one with `k auth can-i get pods --subresource=log -n lesson-access --as ...`.
