- **Data:** `k create cm -h` and `k create secret generic -h` both have `--from-literal` examples. Repeat the flag once per key.
- **Pod skeleton:** `k -n {{.ns}} run app --image={{.IMG_BUSYBOX}} $do --command -- sleep 1d > p.yaml`
- **Docs:** search **Configure a Pod to Use a ConfigMap** and Cmd+F `envFrom` for "every key". On the same page, Cmd+F `configMap:` for the volume.
- **Forget a field? Ask kubectl:**
  `k explain pod.spec.volumes.secret` shows `defaultMode`.
  `k explain pod.spec.containers.volumeMounts` shows `readOnly`.
- **Check:** `k -n {{.ns}} exec app -- ls -l /etc/secret` should show `-r--------`.
