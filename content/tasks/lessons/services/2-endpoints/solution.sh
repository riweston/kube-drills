k -n lesson-svc scale deploy backend --replicas=3
k -n lesson-svc rollout status deploy backend
k -n lesson-svc get endpointslices -l kubernetes.io/service-name=backend-svc
k -n lesson-svc get endpointslices -l kubernetes.io/service-name=backend-svc -o json | jq '[.items[].endpoints[]] | length' > {{.dir}}/endpoints
