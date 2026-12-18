backup_file $W1 /var/lib/kubelet/config.yaml
on $W1 "sed -i 's#clientCAFile: .*#clientCAFile: /etc/kubernetes/pki/ca-bundle.crt#' /var/lib/kubelet/config.yaml
        systemctl disable --now kubelet >/dev/null 2>&1"
for i in $(seq 45); do
  jqk node $W1 'any(.status.conditions[]; .type=="Ready" and .status!="True")' && break
  sleep 2
done
