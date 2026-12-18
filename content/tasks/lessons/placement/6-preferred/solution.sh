k -n lesson-sched patch deploy app --type=json -p '[
  {"op":"add","path":"/spec/template/spec/affinity/nodeAffinity/preferredDuringSchedulingIgnoredDuringExecution","value":[
    {"weight":80,"preference":{"matchExpressions":[{"key":"disk","operator":"In","values":["nvme"]}]}}]}]'
k -n lesson-sched rollout status deploy app
k -n lesson-sched get pod -o wide
