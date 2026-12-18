k -n wu-broken get pods            # ErrImagePull / ImagePullBackOff
k -n wu-broken describe pod -l app=shop | grep -A3 Events
k -n wu-broken set image deploy/shop ngnix={{.IMG_NGINX}}
k -n wu-broken rollout status deploy/shop
