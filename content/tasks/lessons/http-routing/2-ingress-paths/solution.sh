k -n lesson-http patch ingress web --type=json -p '[{"op":"add","path":"/spec/rules/0/http/paths/-","value":
  {"path":"/v2","pathType":"Prefix","backend":{"service":{"name":"web-v2","port":{"number":80}}}}}]'
k -n lesson-http annotate ingress web nginx.ingress.kubernetes.io/rewrite-target=/
