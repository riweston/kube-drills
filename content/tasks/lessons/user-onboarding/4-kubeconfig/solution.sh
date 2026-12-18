SERVER=$(kubectl config view --minify -o jsonpath='{.clusters[0].cluster.server}')
export KUBECONFIG=/opt/course/lesson-users/kubeconfig
kubectl config set-cluster kubernetes --server="$SERVER" --certificate-authority=/etc/kubernetes/pki/ca.crt --embed-certs
kubectl config set-credentials sam --client-certificate=/opt/course/lesson-users/sam.crt --client-key=/opt/course/lesson-users/sam.key --embed-certs
kubectl config set-context sam --cluster=kubernetes --user=sam --namespace=lesson-users
kubectl config use-context sam
kubectl auth whoami
unset KUBECONFIG
