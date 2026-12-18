In Namespace `wu-storage`:

1. Create PersistentVolumeClaim `data` that requests `100Mi` with access mode `ReadWriteOnce`, using the cluster's **default** StorageClass.
2. Create Pod `writer` (image `{{.IMG_BUSYBOX}}`) that mounts the claim at `/data` and runs:

   ```
   sh -c 'echo hello > /data/hello; sleep 3600'
   ```
