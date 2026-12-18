k -n lesson-sched patch deploy app -p '{"spec":{"template":{"spec":{"nodeName":"cka-w2"}}}}'
k -n lesson-sched rollout status deploy app
