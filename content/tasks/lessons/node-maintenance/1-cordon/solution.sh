k cordon cka-w2
k get node cka-w2                 # Ready,SchedulingDisabled
k -n lesson-nodes scale deploy web --replicas=4
k -n lesson-nodes rollout status deploy web
k -n lesson-nodes get pod -o wide
