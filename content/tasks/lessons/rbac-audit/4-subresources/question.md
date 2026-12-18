`deployer` also needs to read Pod logs and scale Deployments in `lesson-access`. It must not exec into
Pods or change them.

Add rules to Role `deployer` so these work:

```
k -n lesson-access logs deploy/web --as system:serviceaccount:lesson-access:deployer
k -n lesson-access scale deploy web --replicas=2 --as system:serviceaccount:lesson-access:deployer
```
