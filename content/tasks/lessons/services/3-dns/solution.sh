echo backend-svc.lesson-svc.svc.cluster.local > {{.dir}}/fqdn
k -n lesson-svc get svc backend-svc -o jsonpath='{.spec.clusterIP}' > {{.dir}}/ip
