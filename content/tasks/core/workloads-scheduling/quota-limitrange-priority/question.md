In Namespace `{{.ns}}`:

1. Create ResourceQuota `compute` with `requests.cpu=1`, `requests.memory=1Gi`, `limits.cpu=2`,
   `limits.memory=2Gi` and `pods=10`.
2. Create LimitRange `defaults` that gives containers:
   - a default request of `cpu=100m`, `memory=128Mi`
   - a default limit of `cpu=200m`, `memory=256Mi`
3. Create PriorityClass `critical-apps` with value `1000000`. It must **not** be the global default.
4. Create Deployment `important` (2 replicas, image `{{.IMG_NGINX}}`) that uses that PriorityClass.

Don't set resources on `important`: the LimitRange should fill them in.
