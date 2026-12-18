Find out the following about this cluster and write it to `{{.dir}}/answers`, one `key=value` per line:

```
cni=<name of the CNI plugin in use>
cni-config=<full path of the CNI config file on the nodes>
pod-cidr=<the cluster's Pod network CIDR>
service-cidr=<the cluster's Service CIDR>
cri-socket=<the CRI endpoint the kubelet talks to>
proxy-mode=<the mode kube-proxy runs in>
```
