Create `/opt/course/lesson-users/kubeconfig` with:

- cluster `kubernetes`, with the server and CA from the admin kubeconfig
- user `sam`, with the certificate and key embedded
- context `sam` (cluster `kubernetes`, user `sam`, Namespace `lesson-users`), set as current
- **no** admin credentials

`KUBECONFIG=/opt/course/lesson-users/kubeconfig kubectl auth whoami` should say `sam`. `kubectl get pods` is still `Forbidden`: sam is
known, but allowed nothing yet.
