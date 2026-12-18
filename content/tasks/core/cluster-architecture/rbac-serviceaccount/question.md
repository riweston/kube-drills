In Namespace `{{.ns}}`:

1. Create ServiceAccount `{{.sa}}`.
2. Create Role `{{.sa}}-role` that allows **create, get, list, update, delete** on
   Deployments, and **get, list** on Pods. Nothing else.
3. Create RoleBinding `{{.sa}}-rb` that binds the Role to the ServiceAccount.

Check your work with `kubectl auth can-i … --as system:serviceaccount:{{.ns}}:{{.sa}}`.
