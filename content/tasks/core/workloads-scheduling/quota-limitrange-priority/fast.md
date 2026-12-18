- **Quota in one line.** The `--hard=` example is in `k create quota -h`:
  `k -n {{.ns}} create quota compute --hard=requests.cpu=1,requests.memory=1Gi,limits.cpu=2,limits.memory=2Gi,pods=10`
- **PriorityClass:** `k create priorityclass -h`. Leave out `--global-default`.
- **LimitRange has no generator.** In the docs, search **Configure Default Memory Requests and Limits for a Namespace** and Cmd+F `defaultRequest`. Copy it, then add cpu next to memory.
- **Deployment:** `k -n {{.ns}} create deploy important --image={{.IMG_NGINX}} --replicas=2 $do > d.yaml`, then add `priorityClassName: critical-apps` under the Pod `spec:`.
- **Check:** `k -n {{.ns}} describe quota compute` should show the Pods counted.
