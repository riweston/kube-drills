k -n lesson-config patch deploy app --type=json -p '[{"op":"add","path":"/spec/template/spec/containers/0/envFrom","value":[
  {"configMapRef":{"name":"app-config"}}]}]'
k -n lesson-config rollout status deploy app
