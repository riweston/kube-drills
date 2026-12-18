- **There's no `create daemonset`, so generate a Deployment and change it:**
  `k -n {{.ns}} create deploy node-agent --image={{.IMG_BUSYBOX}} $do -- sleep infinity > ds.yaml`
  Set `kind: DaemonSet`, then delete `replicas`, `strategy` and `status`.
- **Toleration:** in the docs, search **DaemonSet** and Cmd+F `tolerations`. The example already tolerates `node-role.kubernetes.io/control-plane`, so copy it.
- **Requests:** `k explain ds.spec.template.spec.containers.resources` if you forget the shape.
- **Check:** `k -n {{.ns}} get ds node-agent` should show DESIRED equal to the node count.
