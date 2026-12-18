Deployment `backend` in Namespace `{{.ns}}` exposes a container port named `http`.

1. Create ClusterIP Service `backend-svc` with port `8080` targeting the **named** port `http`.
2. Create NodePort Service `backend-np` with port `80` and nodePort `{{.nodeport}}`.
3. Write the ClusterIP of `backend-svc` to `{{.dir}}/ip`.
4. Write the fully-qualified DNS name of `backend-svc` to `{{.dir}}/fqdn`.
