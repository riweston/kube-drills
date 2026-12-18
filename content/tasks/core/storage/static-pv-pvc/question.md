1. Create PersistentVolume `pv-logs` with:
   - capacity `1Gi`, access mode `ReadWriteOnce`
   - hostPath `/srv/pv-logs`
   - storageClassName `manual`, reclaim policy `Retain`
2. In Namespace `{{.ns}}`, create PersistentVolumeClaim `pvc-logs` with `500Mi`, `ReadWriteOnce`
   and storageClassName `manual`. It must bind to `pv-logs`.
3. In `{{.ns}}`, create Deployment `log-writer` (image `{{.IMG_BUSYBOX}}`) that mounts the claim at
   `/logs` and runs `sh -c 'while true; do date >> /logs/out.log; sleep 5; done'`.
