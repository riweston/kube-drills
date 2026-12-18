k -n {{.ns}} rollout history deploy {{.app}}
k -n {{.ns}} rollout history deploy {{.app}} --revision=1     # image {{.IMG_NGINX_OLD}}
echo 1 > {{.dir}}/revision
k -n {{.ns}} rollout undo deploy {{.app}} --to-revision=1
k -n {{.ns}} patch deploy {{.app}} -p '{"spec":{"strategy":{"rollingUpdate":{"maxSurge":1,"maxUnavailable":0}}}}'
k -n {{.ns}} annotate deploy {{.app}} kubernetes.io/change-cause="rollback to 1.26" --overwrite
k -n {{.ns}} rollout status deploy {{.app}}
