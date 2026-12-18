k -n lesson-resources create quota team-quota --hard=pods=5,requests.cpu=500m,requests.memory=512Mi
sleep 3
k -n lesson-resources describe quota team-quota
k -n lesson-resources get quota team-quota -o jsonpath='{.status.used.requests\.cpu}' > {{.dir}}/cpu-used
cat {{.dir}}/cpu-used     # 100m (api) + 50m (scratch)
