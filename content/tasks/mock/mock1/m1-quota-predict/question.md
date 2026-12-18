In Namespace `m1-quota`:

1. Create ResourceQuota `team-quota` with max 5 Pods, `requests.cpu` 500m and `limits.memory` 1Gi.
2. Create LimitRange `container-defaults` (type Container) with:
   - a default limit of `cpu 100m`, `memory 128Mi`
   - a default request of `cpu 50m`, `memory 64Mi`
   - a max memory of `256Mi`
3. Create Deployment `filler` (image `{{.IMG_BUSYBOX}}`, command `sleep 1d`) with 6 replicas and
   **no** resources set.
4. Write the number of Pods that actually got created for `filler` to `{{.dir}}/pods`.
