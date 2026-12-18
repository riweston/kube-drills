ServiceAccount `deployer` should manage Deployments in `lesson-access`, but
`kubectl auth can-i create deployments -n lesson-access --as system:serviceaccount:lesson-access:deployer`
says `no`.

Role `deployer` and RoleBinding `deployer` already exist. Find what's wrong and fix it, without creating
any new Roles or RoleBindings.
