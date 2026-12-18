`crictl` talks to the container runtime directly, on the node. It still works when the API server or
the kubelet doesn't. In this lesson you'll use the node-level tools.

Pod `ticker` in Namespace `lesson-node` runs on `cka-w1`.

1. Find its container with `crictl` on `cka-w1`, and write the container ID to `{{.dir}}/container-id`.
2. Write that container's logs, as `crictl` shows them, to `{{.dir}}/logs`.
