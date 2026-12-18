mkdir -p $STATE
kc={{.dir}}/kubeconfig
rm -f $kc
for u in ana ops-bot; do
  openssl req -x509 -newkey rsa:2048 -nodes -days 365 -subj "/CN=$u/O=staff" -keyout $STATE/{{.id}}-$u.key -out $STATE/{{.id}}-$u.crt >/dev/null 2>&1
done
KUBECONFIG=$kc kubectl config set-credentials dev --client-certificate=$STATE/{{.id}}-ana.crt --client-key=$STATE/{{.id}}-ana.key --embed-certs >/dev/null
KUBECONFIG=$kc kubectl config set-credentials west-admin --client-certificate=$STATE/{{.id}}-ops-bot.crt --client-key=$STATE/{{.id}}-ops-bot.key --embed-certs >/dev/null
KUBECONFIG=$kc kubectl config set-cluster east --server=https://10.1.0.1:6443 --insecure-skip-tls-verify >/dev/null
KUBECONFIG=$kc kubectl config set-cluster west --server=https://10.2.0.1:6443 --insecure-skip-tls-verify >/dev/null
KUBECONFIG=$kc kubectl config set-context dev-east --cluster=east --user=dev >/dev/null
KUBECONFIG=$kc kubectl config set-context ops-west --cluster=west --user=west-admin >/dev/null
KUBECONFIG=$kc kubectl config set-context staging --cluster=east --user=dev --namespace=staging >/dev/null
KUBECONFIG=$kc kubectl config use-context dev-east >/dev/null
chmod 644 $kc
