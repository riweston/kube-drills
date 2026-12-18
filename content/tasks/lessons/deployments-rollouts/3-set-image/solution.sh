k -n lesson-deploy set image deploy/web nginx={{.IMG_NGINX}}
k -n lesson-deploy annotate deploy web kubernetes.io/change-cause="upgrade to 1.27" --overwrite
k -n lesson-deploy rollout status deploy web
