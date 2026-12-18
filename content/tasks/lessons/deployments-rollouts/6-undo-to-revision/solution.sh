k -n lesson-deploy rollout history deploy web
for r in $(k -n lesson-deploy rollout history deploy web | awk 'NR>2 {print $1}'); do
  k -n lesson-deploy rollout history deploy web --revision=$r | grep -q '{{.IMG_NGINX_OLD}}' && rev=$r
done
k -n lesson-deploy rollout undo deploy web --to-revision=$rev
k -n lesson-deploy rollout status deploy web
