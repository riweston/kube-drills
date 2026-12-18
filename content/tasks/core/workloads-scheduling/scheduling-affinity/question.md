In Namespace `{{.ns}}`:

1. Create Pod `cp-pod` (image `{{.IMG_HTTPD}}`) that runs **only** on the control-plane node.
   Don't remove the control-plane taint.
2. Add the label `disk=ssd` to node `cka-w1`.
3. Create Deployment `fast` (2 replicas, image `{{.IMG_NGINX}}`) whose Pods may only be scheduled
   on nodes whose `disk` label is `ssd` or `nvme`. Use **required** node affinity.
