Some things need to run on every node: log shippers, monitoring agents, network plugins. That's what a
DaemonSet is for.

In Namespace `lesson-ds`, create DaemonSet `log-agent` (image `{{.IMG_BUSYBOX}}`, command `sleep infinity`).

**Done when:** a `log-agent` Pod is ready on every worker node.
