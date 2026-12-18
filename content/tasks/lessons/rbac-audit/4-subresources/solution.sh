k -n lesson-access patch role deployer --type=json -p '[
  {"op":"add","path":"/rules/-","value":{"apiGroups":[""],"resources":["pods"],"verbs":["get","list"]}},
  {"op":"add","path":"/rules/-","value":{"apiGroups":[""],"resources":["pods/log"],"verbs":["get"]}},
  {"op":"add","path":"/rules/-","value":{"apiGroups":["apps"],"resources":["deployments/scale"],"verbs":["get","patch"]}}]'
k -n lesson-access rollout status deploy web --timeout=60s
k -n lesson-access logs deploy/web --as system:serviceaccount:lesson-access:deployer | tail -2
k -n lesson-access scale deploy web --replicas=2 --as system:serviceaccount:lesson-access:deployer
