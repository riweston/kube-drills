KC={{.dir}}/kubeconfig
k config get-contexts -o name --kubeconfig $KC > {{.dir}}/contexts
k config view --kubeconfig $KC -o jsonpath='{.clusters[?(@.name=="west")].cluster.server}' > {{.dir}}/ops-west-server
k config view --raw --kubeconfig $KC -o jsonpath='{.users[?(@.name=="west-admin")].user.client-certificate-data}' \
  | base64 -d | openssl x509 -noout -subject -nameopt multiline | awk '/commonName/ {print $3}' > {{.dir}}/ops-west-user
cat {{.dir}}/contexts {{.dir}}/ops-west-server {{.dir}}/ops-west-user
