k -n lesson-debug describe pod -l app=shop | grep -i readiness
k -n lesson-debug patch deploy shop --type=json -p '[{"op":"replace","path":"/spec/template/spec/containers/0/readinessProbe/httpGet/path","value":"/"}]'
k -n lesson-debug rollout status deploy shop
