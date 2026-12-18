E="--endpoints=https://127.0.0.1:2379 --cacert=/etc/kubernetes/pki/etcd/ca.crt --cert=/etc/kubernetes/pki/etcd/server.crt --key=/etc/kubernetes/pki/etcd/server.key"
sudo etcdctl $E snapshot save {{.dir}}/snapshot.db
sudo etcdutl snapshot status {{.dir}}/snapshot.db -w table
sudo etcdutl snapshot status {{.dir}}/snapshot.db -w json | jq .totalKey > {{.dir}}/keys
