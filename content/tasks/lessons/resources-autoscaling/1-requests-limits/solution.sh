k -n lesson-resources set resources deploy api --requests=cpu=100m,memory=64Mi --limits=cpu=200m,memory=128Mi
k -n lesson-resources rollout status deploy api
