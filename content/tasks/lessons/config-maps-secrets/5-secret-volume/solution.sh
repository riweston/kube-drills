k -n lesson-config patch deploy app -p '{"spec":{"template":{"spec":{
  "volumes":[{"name":"db","secret":{"secretName":"db-creds","defaultMode":256}}],
  "containers":[{"name":"app","volumeMounts":[{"name":"db","mountPath":"/etc/db"}]}]}}}}'
k -n lesson-config rollout status deploy app
