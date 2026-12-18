- **Work down the chain:** Pod ready? Service selects it? Ports line up?
  `k -n {{.ns}} get pod --show-labels` shows READY and labels.
  `k -n {{.ns}} describe svc api` shows the Selector, TargetPort and Endpoints.
  `k -n {{.ns}} describe pod <name>` shows `Readiness probe failed` in the Events.
- An empty Endpoints line means a selector or readiness problem. A filled one that still fails means a port problem.
- **Fix:** `k -n {{.ns}} edit deploy api` and `k -n {{.ns}} edit svc api`.
- **Check:** `k run t --rm -it --image={{.IMG_BUSYBOX}} -- wget -qO- -T2 api.{{.ns}}`
