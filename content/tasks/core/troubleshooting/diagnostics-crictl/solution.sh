k -n {{.ns}} top pod --sort-by=cpu --no-headers | head -1 | awk '{print $1}' > {{.dir}}/top-pod
NODE=$(k -n {{.ns}} get pod cpu-burner -o jsonpath='{.spec.nodeName}')
ssh $NODE sudo crictl ps --name cpu-burner -q > {{.dir}}/container-id
ssh $NODE sudo crictl inspect $(cat {{.dir}}/container-id) | grep -o 'io\.containerd\.runc\.v2' | head -1 > {{.dir}}/runtime-type
echo 'kubectl -n kube-system get events --sort-by=.metadata.creationTimestamp' > {{.dir}}/events.sh
