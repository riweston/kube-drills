k get pc
MAX=$(k get pc -o json | jq '[.items[]|select(.metadata.name|startswith("system-")|not)|.value]|max')
k create priorityclass top-tier --value=$((MAX-1))
k -n m1-prio patch deploy batch -p '{"spec":{"template":{"spec":{"priorityClassName":"top-tier"}}}}'
k -n m1-prio rollout status deploy batch
