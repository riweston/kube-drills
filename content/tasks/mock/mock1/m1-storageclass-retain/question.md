1. Create StorageClass `retain-local` with provisioner `rancher.io/local-path`, reclaim policy
   `Retain` and binding mode `WaitForFirstConsumer`. Make it the **only** default StorageClass.
2. In Namespace `m1-st`, create PersistentVolumeClaim `claim` (`300Mi`, `ReadWriteOnce`, no
   storageClassName).
3. In `m1-st`, create Pod `consumer` (image `{{.IMG_NGINX}}`) that mounts `claim` at
   `/usr/share/nginx/html`.
4. Write the name of the PersistentVolume that got provisioned to `{{.dir}}/pv-name`.
