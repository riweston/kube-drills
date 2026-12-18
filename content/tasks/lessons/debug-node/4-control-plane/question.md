When the API server is down, `kubectl logs` is too. The control plane's logs are still on `cka-cp`,
under `/var/log/pods`, and through `crictl`.

1. Write the path of the kube-scheduler Pod's folder under `/var/log/pods` to `{{.dir}}/log-dir`.
2. Write the kube-scheduler container's logs, read with `crictl`, to `{{.dir}}/scheduler.log`.
