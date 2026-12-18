cd {{.dir}}
openssl genrsa -out bob.key 2048
openssl req -new -key bob.key -subj "/O=ops/CN=ops-bob" -out bob.csr
cat <<YAML | k apply -f -
apiVersion: certificates.k8s.io/v1
kind: CertificateSigningRequest
metadata: {name: ops-bob}
spec:
  request: $(base64 -w0 bob.csr)
  signerName: kubernetes.io/kube-apiserver-client
  usages: [client auth]
YAML
k certificate approve ops-bob
until k get csr ops-bob -o jsonpath='{.status.certificate}' | grep -q .; do sleep 1; done
k get csr ops-bob -o jsonpath='{.status.certificate}' | base64 -d > bob.crt
k create clusterrole node-reader --verb=get,list,watch --resource=nodes
k create clusterrolebinding ops-bob-node-reader --clusterrole=node-reader --group=ops
k config view --raw --minify > kubeconfig
export KUBECONFIG={{.dir}}/kubeconfig
ADMIN_CTX=$(kubectl config current-context)        # cka in your terminal
kubectl config set-credentials ops-bob --client-key=bob.key --client-certificate=bob.crt --embed-certs
kubectl config set-context ops-bob --cluster=kubernetes --user=ops-bob
kubectl config use-context ops-bob
kubectl config delete-context "$ADMIN_CTX"
kubectl config delete-user kubernetes-admin
