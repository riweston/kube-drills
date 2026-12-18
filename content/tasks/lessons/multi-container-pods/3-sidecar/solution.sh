k -n lesson-pods patch deploy site --type=json -p '[{"op":"add","path":"/spec/template/spec/containers/-","value":
  {"name":"ticker","image":"{{.IMG_BUSYBOX}}","command":["sh","-c","while true; do date >> /html/ticks.txt; sleep 2; done"],
   "volumeMounts":[{"name":"html","mountPath":"/html"}]}}]'
k -n lesson-pods rollout status deploy site
