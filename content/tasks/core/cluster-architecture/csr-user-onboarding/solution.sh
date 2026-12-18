cd {{.dir}}
openssl genrsa -out {{.user}}.key 2048
openssl req -new -key {{.user}}.key -subj "/CN={{.user}}" -out {{.user}}.csr
cat <<YAML | k apply -f -
apiVersion: certificates.k8s.io/v1
kind: CertificateSigningRequest
metadata: {name: {{.user}}}
spec:
  request: $(base64 -w0 {{.user}}.csr)
  signerName: kubernetes.io/kube-apiserver-client
  expirationSeconds: 86400
  usages: [client auth]
YAML
k certificate approve {{.user}}
until k get csr {{.user}} -o jsonpath='{.status.certificate}' | grep -q .; do sleep 1; done
k get csr {{.user}} -o jsonpath='{.status.certificate}' | base64 -d > {{.user}}.crt

k config view --raw --minify > kubeconfig          # cluster "kubernetes" + admin user
export KUBECONFIG={{.dir}}/kubeconfig
ADMIN_CTX=$(kubectl config current-context)        # cka in your terminal
kubectl config set-credentials {{.user}} --client-key={{.user}}.key --client-certificate={{.user}}.crt --embed-certs
kubectl config set-context {{.user}} --cluster=kubernetes --user={{.user}} --namespace={{.ns}}
kubectl config use-context {{.user}}
kubectl config delete-context "$ADMIN_CTX"
kubectl config delete-user kubernetes-admin
unset KUBECONFIG
k -n {{.ns}} create rolebinding {{.user}}-view --clusterrole=view --user={{.user}}
