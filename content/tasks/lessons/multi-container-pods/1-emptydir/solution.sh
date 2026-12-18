k -n lesson-pods patch deploy site -p '{"spec":{"template":{"spec":{
  "volumes":[{"name":"html","emptyDir":{}}],
  "containers":[{"name":"web","volumeMounts":[{"name":"html","mountPath":"/usr/share/nginx/html"}]}]}}}}'
k -n lesson-pods rollout status deploy site
