- **Generate one rule, then copy it.** `create role` gives every resource the same verbs, so:
  `k -n {{.ns}} create role {{.sa}}-role --verb=create,get,list,update,delete --resource=deployments $do > r.yaml`
  Copy the rule and change it to `pods` with `get,list`. Pods use `apiGroups: [""]`.
- **Not sure of a group?** `k api-resources | grep -i deploy`
- **Bind:** `k -n {{.ns}} create rolebinding {{.sa}}-rb --role={{.sa}}-role --serviceaccount={{.ns}}:{{.sa}}`
- **Check:** `k auth can-i --list -n {{.ns}} --as system:serviceaccount:{{.ns}}:{{.sa}}`
