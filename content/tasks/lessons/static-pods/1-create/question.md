A static Pod is run by a node's kubelet from a file on that node, with no scheduler or controller.
That's how the control plane itself runs.

Create a static Pod `web-static` (image `{{.IMG_NGINX}}`) on node `cka-w1`.

**Done when:** `kubectl get pod web-static-cka-w1` shows it `Running`.
