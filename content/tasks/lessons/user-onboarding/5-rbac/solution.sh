k -n lesson-users create rolebinding sam-view --clusterrole=view --user=sam
KUBECONFIG=/opt/course/lesson-users/kubeconfig kubectl get pods
