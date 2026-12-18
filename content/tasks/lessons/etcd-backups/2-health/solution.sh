E="--endpoints=https://127.0.0.1:2379 --cacert=/etc/kubernetes/pki/etcd/ca.crt --cert=/etc/kubernetes/pki/etcd/server.crt --key=/etc/kubernetes/pki/etcd/server.key"
sudo etcdctl $E endpoint health > {{.dir}}/health 2>&1
sudo etcdctl $E member list > {{.dir}}/members
cat {{.dir}}/health {{.dir}}/members
