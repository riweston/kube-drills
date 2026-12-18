1. Add the label `disk=ssd` to node `cka-w1`.
2. In Namespace `wu-sched`, create Pod `fast` (image `{{.IMG_NGINX}}`) that may only be scheduled on nodes with that label.
