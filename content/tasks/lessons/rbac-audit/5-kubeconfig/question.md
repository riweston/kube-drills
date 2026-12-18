You're given the kubeconfig `{{.dir}}/kubeconfig`. Don't change its current context.

1. Write all its context names to `{{.dir}}/contexts`, one per line.
2. Write the API server URL that context `ops-west` connects to, to `{{.dir}}/ops-west-server`.
3. Write the username context `ops-west` authenticates as, to `{{.dir}}/ops-west-user`. That's the CN in
   its client certificate, not the name of the user entry.
