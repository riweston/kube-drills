Namespace `{{.ns}}` runs Pods `frontend`, `backend` and `db` (each labelled `app=<name>`), each
with a Service on port 80.

In `{{.ns}}`:

1. Create NetworkPolicy `deny-all` that denies all ingress to every Pod.
2. Create NetworkPolicy `allow-frontend-to-backend` so that `backend` accepts TCP 80 only from Pods
   labelled `app=frontend`.
3. Create NetworkPolicy `allow-to-db` so that `db` accepts TCP 80 from:
   - Pods labelled `app=backend` in `{{.ns}}`
   - **and** any Pod in Namespaces labelled `team=ops`
