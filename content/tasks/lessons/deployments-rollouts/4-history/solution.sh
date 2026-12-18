k -n lesson-deploy rollout history deploy web
k -n lesson-deploy rollout history deploy web --revision=1 | grep Image
echo 1 > {{.dir}}/revision
