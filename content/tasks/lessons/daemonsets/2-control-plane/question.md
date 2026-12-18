`log-agent` skipped `cka-cp`. Control-plane nodes carry a taint that keeps ordinary Pods off them.

Make `log-agent` run on `cka-cp` as well, without removing the taint.

**Done when:** a `log-agent` Pod is ready on every node, the control plane included.
