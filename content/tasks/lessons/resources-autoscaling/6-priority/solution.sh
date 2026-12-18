k create priorityclass lesson-high --value=100000
k -n lesson-resources patch deploy api -p '{"spec":{"template":{"spec":{"priorityClassName":"lesson-high"}}}}'
k -n lesson-resources rollout status deploy api
