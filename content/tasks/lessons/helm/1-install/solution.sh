helm repo add cka http://localhost:8879 && helm repo update
helm search repo cka/webapp --versions
helm -n lesson-helm install web cka/webapp --version 0.1.0 --set replicaCount=2
