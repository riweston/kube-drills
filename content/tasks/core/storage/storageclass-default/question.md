1. Create StorageClass `fast-local` with:
   - provisioner `rancher.io/local-path`
   - reclaimPolicy `Retain`
   - volumeBindingMode `WaitForFirstConsumer`
2. Make `fast-local` the **only** default StorageClass in the cluster.
3. In Namespace `{{.ns}}`, create PersistentVolumeClaim `data` with `500Mi` and `ReadWriteOnce`,
   **without** setting `storageClassName`.
4. In `{{.ns}}`, create Pod `writer` (image `{{.IMG_BUSYBOX}}`, command `sleep 1d`) that mounts
   `data` at `/data`.
