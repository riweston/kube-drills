A Service sends traffic to every ready Pod its selector matches. The list of Pod IPs is in its
EndpointSlice.

1. Scale `backend` to 3 replicas.
2. Write how many endpoints `backend-svc` now has to `{{.dir}}/endpoints`.
