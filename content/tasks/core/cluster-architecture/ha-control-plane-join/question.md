You'll add a second control-plane node to this cluster later, to make it highly available.
Prepare everything that node will need, but don't join anything.

1. Upload the control-plane certificates to the cluster so a joining control-plane node can
   download them. Write the certificate key you get to `{{.dir}}/certificate-key`.
2. Write the complete `kubeadm join` command the new node must run to
   `{{.dir}}/join-control-plane.sh`. It must use a valid token and the certificate key from step 1.
3. Write the stable shared address this cluster was initialised with (`host:port`) to
   `{{.dir}}/endpoint`. Every control-plane node and kubelet reaches the API through it, not
   through one node's own IP.

The uploaded certificates expire after two hours.
