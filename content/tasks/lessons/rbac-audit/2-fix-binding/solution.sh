k -n lesson-access describe rolebinding deployer
k -n lesson-access patch rolebinding deployer --type=json -p '[{"op":"replace","path":"/subjects/0/namespace","value":"lesson-access"}]'
k auth can-i create deployments -n lesson-access --as system:serviceaccount:lesson-access:deployer
