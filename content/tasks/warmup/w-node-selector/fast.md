- **Label:** `k label node cka-w1 disk=ssd` (`k label -h` has examples).
- **Pod skeleton:** `k -n wu-sched run fast --image={{.IMG_NGINX}} $do > p.yaml`, then add two lines under `spec:`:
  ```
  nodeSelector:
    disk: ssd
  ```
- **Docs:** search **Assign Pods to Nodes** and Cmd+F `nodeSelector:`.
- **Check:** `k -n wu-sched get pod fast -o wide` should show it on cka-w1.
