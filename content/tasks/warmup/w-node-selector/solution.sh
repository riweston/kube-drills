k label node cka-w1 disk=ssd
k -n wu-sched run fast --image={{.IMG_NGINX}} --overrides='{"spec":{"nodeSelector":{"disk":"ssd"}}}'
