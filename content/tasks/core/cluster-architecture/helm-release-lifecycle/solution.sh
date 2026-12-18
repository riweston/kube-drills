helm repo add cka http://localhost:8879 --force-update && helm repo update
helm search repo cka/webapp --versions
helm -n {{.ns}} install web cka/webapp --version 0.1.0 --set replicaCount=2 --set service.type=NodePort
helm -n {{.ns}} upgrade web cka/webapp --version 0.2.0 --reuse-values
helm -n {{.ns}} history legacy
helm -n {{.ns}} rollback legacy 1
