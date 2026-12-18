- **What you need on the control plane:**
  `k describe node cka-cp | grep -i taint` gives the key to tolerate.
  `k get node cka-cp --show-labels` gives a label to select on.
- **Docs, Pod:** search **Taints and Tolerations** and Cmd+F `tolerations:`.
- **Docs, Deployment:** search **Assign Pods to Nodes using Node Affinity** and Cmd+F `requiredDuringScheduling`. The example already uses `operator: In` with a values list.
- **Skeletons:**
  `k -n {{.ns}} run cp-pod --image={{.IMG_HTTPD}} $do > p.yaml`
  `k -n {{.ns}} create deploy fast --image={{.IMG_NGINX}} --replicas=2 $do > d.yaml`
- **Check:** `k -n {{.ns}} get pod -o wide`
