k -n {{.ns}} create sa {{.sa}}
cat <<YAML | k apply -f -
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata: {name: {{.sa}}-role, namespace: {{.ns}}}
rules:
- apiGroups: [apps]
  resources: [deployments]
  verbs: [create, get, list, update, delete]
- apiGroups: [""]
  resources: [pods]
  verbs: [get, list]
YAML
k -n {{.ns}} create rolebinding {{.sa}}-rb --role={{.sa}}-role --serviceaccount={{.ns}}:{{.sa}}
k auth can-i delete pods -n {{.ns}} --as system:serviceaccount:{{.ns}}:{{.sa}} || true   # no
