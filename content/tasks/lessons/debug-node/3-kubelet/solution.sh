ssh cka-w1 sudo systemctl disable --now kubelet
k wait node cka-w1 --for=condition=Ready=Unknown --timeout=90s
k get node cka-w1 --no-headers | awk '{print $2}' > {{.dir}}/status
ssh cka-w1 sudo systemctl status kubelet --no-pager || true
ssh cka-w1 sudo systemctl enable --now kubelet
k wait node cka-w1 --for=condition=Ready --timeout=120s
