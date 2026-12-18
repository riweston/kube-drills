k -n lesson-config patch deploy app -p '{"spec":{"template":{"spec":{
  "volumes":[{"name":"config","configMap":{"name":"app-config"}}],
  "containers":[{"name":"app","volumeMounts":[{"name":"config","mountPath":"/etc/app","readOnly":true}]}]}}}}'
k -n lesson-config rollout status deploy app
