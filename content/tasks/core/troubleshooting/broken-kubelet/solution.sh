k describe node cka-w1 | grep -A3 Conditions       # Kubelet stopped posting node status
ssh cka-w1 sudo systemctl status kubelet --no-pager || true    # inactive, disabled
ssh cka-w1 sudo systemctl enable --now kubelet
ssh cka-w1 sudo journalctl -u kubelet -n 20 --no-pager || true # unable to load client CA file .../ca-bundle.crt
ssh cka-w1 "sudo sed -i 's#clientCAFile: .*#clientCAFile: /etc/kubernetes/pki/ca.crt#' /var/lib/kubelet/config.yaml"
ssh cka-w1 sudo systemctl restart kubelet
