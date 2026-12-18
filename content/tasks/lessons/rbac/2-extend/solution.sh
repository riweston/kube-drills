k -n lesson-rbac patch role ci-bot-role --type=json -p '[{"op":"add","path":"/rules/-","value":
  {"apiGroups":["apps"],"resources":["deployments"],"verbs":["create","get","list","update","delete"]}}]'
k auth can-i create deployments -n lesson-rbac --as system:serviceaccount:lesson-rbac:ci-bot
