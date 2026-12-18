k -n lesson-debug get pod
k -n lesson-debug get pod -l app=shop -o jsonpath='{.items[0].status.containerStatuses[0].state.waiting.reason}' > {{.dir}}/status
cat {{.dir}}/status
k -n lesson-debug set image deploy shop nginx={{.IMG_NGINX}}
