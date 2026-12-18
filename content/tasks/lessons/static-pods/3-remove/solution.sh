k delete pod web-static-cka-w1 --wait=false
sleep 5; k get pod web-static-cka-w1
ssh cka-w1 "sudo grep -l 'name: web-static' /etc/kubernetes/manifests/* | xargs sudo rm -f"
sleep 15
