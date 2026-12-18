To reach `backend` from outside the cluster, open a port on every node.

Create NodePort Service `backend-np` for `backend` with port `80`, target port `http`, and nodePort `30290`.

**Done when:** `curl http://cka-w2:30290` from `cka-cp` returns `It works!`.
