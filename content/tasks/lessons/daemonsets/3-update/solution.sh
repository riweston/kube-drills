k -n lesson-ds set resources ds log-agent --requests=cpu=5m,memory=10Mi
k -n lesson-ds rollout status ds log-agent
