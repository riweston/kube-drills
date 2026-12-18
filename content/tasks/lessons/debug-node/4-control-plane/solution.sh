ls -d /var/log/pods/kube-system_kube-scheduler-cka-cp_* | head -1 > {{.dir}}/log-dir
ID=$(sudo crictl ps --name kube-scheduler -q | head -1)
sudo crictl logs "$ID" > {{.dir}}/scheduler.log 2>&1
head -3 {{.dir}}/scheduler.log
