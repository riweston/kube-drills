k -n lesson-debug get pod
p=$(k -n lesson-debug get pod -l app=shop -o jsonpath='{.items[0].metadata.name}')
k -n lesson-debug describe pod $p | grep -A3 Events
k -n lesson-debug get pod $p -o jsonpath='{.status.conditions[?(@.type=="PodScheduled")].message}' > {{.dir}}/reason
k -n lesson-debug set resources deploy shop --requests=cpu=50m,memory=32Mi
