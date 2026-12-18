k -n lesson-deploy create deployment web --image={{.IMG_NGINX_OLD}} --replicas=2
k -n lesson-deploy rollout status deploy web
