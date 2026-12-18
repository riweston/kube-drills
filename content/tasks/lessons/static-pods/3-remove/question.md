1. Delete the mirror Pod with `kubectl delete pod web-static-cka-w1`, then run `kubectl get pod web-static-cka-w1`
   a few seconds later. It comes back: the kubelet still has the file.
2. Remove `web-static` so that it stays gone.
