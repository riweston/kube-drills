k describe node cka-cp | grep -i taint      # node-role.kubernetes.io/control-plane:NoSchedule
k -n lesson-ds patch ds log-agent -p '{"spec":{"template":{"spec":{"tolerations":[
  {"key":"node-role.kubernetes.io/control-plane","operator":"Exists","effect":"NoSchedule"}]}}}}'
k -n lesson-ds rollout status ds log-agent
