k -n m1-ing create secret tls portal-tls --cert={{.dir}}/tls.crt --key={{.dir}}/tls.key
k -n m1-ing create ingress portal --class=nginx \
  --rule="portal.cka.local/*=ui:80,tls=portal-tls" --rule="portal.cka.local/api*=api:8080"
