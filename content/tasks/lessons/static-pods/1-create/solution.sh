k run web-static --image={{.IMG_NGINX}} --dry-run=client -o yaml > /tmp/web-static.yaml
scp -q /tmp/web-static.yaml cka-w1:/tmp/
ssh cka-w1 sudo cp /tmp/web-static.yaml /etc/kubernetes/manifests/
k wait pod web-static-cka-w1 --for=condition=Ready --timeout=60s 2>/dev/null || sleep 20
