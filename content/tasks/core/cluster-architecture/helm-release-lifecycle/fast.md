- **Copy from `helm <cmd> -h`.** Every flag you need is there:
  `helm repo add cka http://localhost:8879`, then `helm search repo cka --versions`
  `helm -n {{.ns}} install web cka/webapp --version 0.1.0 --set replicaCount=2 --set service.type=NodePort`
  `helm -n {{.ns}} upgrade web cka/webapp --version 0.2.0 --reuse-values`
  `helm -n {{.ns}} history legacy`, then `helm -n {{.ns}} rollback legacy 1`
- **Check:** `helm -n {{.ns}} list` and `helm -n {{.ns}} get values web`
