In Namespace `{{.ns}}`, create DaemonSet `node-agent` with:

- image `{{.IMG_BUSYBOX}}`, command `sleep infinity`
- label `app=node-agent`
- requests `cpu: 5m` and `memory: 10Mi`

**Done when:** a `node-agent` Pod runs on **every** node in the cluster, the control plane included.
