k -n lesson-deploy set image deploy/web nginx=nginx:1.99-bogus
sleep 10
k -n lesson-deploy get deploy web                  # READY 3/4: the rollout stalls
k -n lesson-deploy get deploy web -o jsonpath='{.status.readyReplicas}' > {{.dir}}/ready
k -n lesson-deploy rollout undo deploy web
k -n lesson-deploy rollout status deploy web
