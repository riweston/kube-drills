1. Write the name of the Pod in Namespace `{{.ns}}` that uses the most CPU to `{{.dir}}/top-pod`.
2. Find the container of Pod `cpu-burner` with `crictl` on the node it runs on. Write the container
   ID to `{{.dir}}/container-id`, and its `runtimeType` (from `crictl inspect`) to
   `{{.dir}}/runtime-type`.
3. Write a kubectl command that lists all events in `kube-system`, sorted by creation time,
   to `{{.dir}}/events.sh`. It must run.
