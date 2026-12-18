k label node cka-w1 disk=ssd --overwrite
k -n lesson-sched patch deploy app --type=json -p '[
  {"op":"remove","path":"/spec/template/spec/nodeName"},
  {"op":"add","path":"/spec/template/spec/nodeSelector","value":{"disk":"ssd"}}]'
k -n lesson-sched rollout status deploy app
