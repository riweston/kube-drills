k -n kube-system get cm coredns -o jsonpath='{.data.Corefile}' > {{.dir}}/Corefile.bak
# interactive way: k -n kube-system edit cm coredns, and add above the kubernetes block:
#     hosts {
#        {{.ip}} {{.host}}.cka.internal
#        fallthrough
#     }
k -n kube-system get cm coredns -o json \
  | jq '.data.Corefile |= sub("(?<k>\\s+kubernetes cluster\\.local)"; "\n    hosts {\n       {{.ip}} {{.host}}.cka.internal\n       fallthrough\n    }\(.k)")' \
  | k apply -f -
k -n kube-system rollout restart deploy coredns
k -n kube-system rollout status deploy coredns
k -n kube-system get svc kube-dns -o jsonpath='{.spec.clusterIP}' > {{.dir}}/dns-ip
