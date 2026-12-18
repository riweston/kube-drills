k -n lesson-pods patch deploy site --type=json -p '[{"op":"add","path":"/spec/template/spec/initContainers","value":[
  {"name":"setup","image":"{{.IMG_BUSYBOX}}","command":["sh","-c","echo hello from init > /work/index.html"],
   "volumeMounts":[{"name":"html","mountPath":"/work"}]}]}]'
k -n lesson-pods rollout status deploy site
