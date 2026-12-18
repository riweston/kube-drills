k -n lesson-sched patch deploy app -p '{"spec":{"template":{"spec":{"tolerations":[
  {"key":"dedicated","operator":"Equal","value":"fast","effect":"NoSchedule"}]}}}}'
k -n lesson-sched rollout status deploy app
