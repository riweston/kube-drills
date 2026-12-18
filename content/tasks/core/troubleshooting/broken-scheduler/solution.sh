k -n {{.ns}} describe pod -l app=pending-app | grep -A3 Events || true   # no events: nothing schedules
k -n kube-system get pod | grep scheduler                                 # CrashLoopBackOff
k -n kube-system logs kube-scheduler-cka-cp --tail=3 || true              # stat …/scheduler.config: no such file
sudo sed -i 's#--kubeconfig=/etc/kubernetes/scheduler.config#--kubeconfig=/etc/kubernetes/scheduler.conf#' /etc/kubernetes/manifests/kube-scheduler.yaml
