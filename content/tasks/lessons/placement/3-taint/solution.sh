k taint node cka-w1 dedicated=fast:NoSchedule
k -n lesson-sched rollout restart deploy app
sleep 5
p=$(k -n lesson-sched get pod -l app=app --field-selector=status.phase=Pending -o name | head -1)
k -n lesson-sched get $p -o jsonpath='{.status.conditions[?(@.type=="PodScheduled")].message}' > {{.dir}}/reason
cat {{.dir}}/reason
