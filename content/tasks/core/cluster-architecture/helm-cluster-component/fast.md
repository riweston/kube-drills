- **Read the chart's knobs first:** `helm show values cka/node-agent --version 1.0.0`. Look for the CRD switch and `tolerations`.
- **`helm template` takes the same flags as `helm install`.** Get the install line right, then swap the verb:
  `helm template agent cka/node-agent --version 1.0.0 -n {{.ns}} --set crds.install=false > {{.dir}}/agent.yaml`
- **Tolerations are a list, so put them in a values file.** Copy the toleration from the docs page **DaemonSet** (Cmd+F `tolerations`), then `helm install ... -f values.yaml --create-namespace`.
- **Check:** `k -n {{.ns}} get ds` should show DESIRED equal to the node count.
