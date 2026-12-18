Before you change a kubeadm cluster you need to know where its parts live. Nothing here needs
changing: just look things up.

1. Write the directory the kubelet on `cka-cp` reads static Pod manifests from to `{{.dir}}/static-pods`.
2. Write the tag of the etcd image the cluster runs (the part after `:`) to `{{.dir}}/etcd-version`.
3. Write the IP range Services get their ClusterIPs from to `{{.dir}}/service-cidr`.
4. Write the path of the kubelet's config file on `cka-w1` to `{{.dir}}/kubelet-config`.
