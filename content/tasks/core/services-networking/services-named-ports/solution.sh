k -n {{.ns}} expose deploy backend --name=backend-svc --port=8080 --target-port=http
k -n {{.ns}} expose deploy backend --name=backend-np --type=NodePort --port=80 --target-port=http $do > /tmp/np.yaml
sed -i 's/^  - port: 80$/  - port: 80\n    nodePort: {{.nodeport}}/' /tmp/np.yaml
k apply -f /tmp/np.yaml
k -n {{.ns}} get svc backend-svc -o jsonpath='{.spec.clusterIP}' > {{.dir}}/ip
echo backend-svc.{{.ns}}.svc.cluster.local > {{.dir}}/fqdn
