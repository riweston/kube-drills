k -n lesson-config create configmap app-config --from-literal=APP_MODE=dev --from-literal=APP_COLOR=blue
k -n lesson-config patch deploy app --type=json -p '[{"op":"add","path":"/spec/template/spec/containers/0/env","value":[
  {"name":"MODE","valueFrom":{"configMapKeyRef":{"name":"app-config","key":"APP_MODE"}}}]}]'
k -n lesson-config rollout status deploy app
