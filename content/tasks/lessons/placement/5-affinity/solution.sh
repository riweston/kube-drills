k label node cka-w2 disk=nvme --overwrite
k -n lesson-sched patch deploy app --type=json -p '[
  {"op":"remove","path":"/spec/template/spec/nodeSelector"},
  {"op":"add","path":"/spec/template/spec/affinity","value":{"nodeAffinity":{"requiredDuringSchedulingIgnoredDuringExecution":
    {"nodeSelectorTerms":[{"matchExpressions":[{"key":"disk","operator":"In","values":["ssd","nvme"]}]}]}}}}]'
k -n lesson-sched scale deploy app --replicas=4
k -n lesson-sched rollout status deploy app
