Namespace `lesson-np` runs Pods `frontend`, `backend` and `db` (each labelled `app=<name>`), each with
a Service on port 80. Right now every Pod can reach every other.

Create NetworkPolicy `allow-frontend-to-backend` so that `backend` accepts TCP 80 **only** from Pods
labelled `app=frontend`.

`db` stays open to everyone: a policy only affects the Pods it selects.
