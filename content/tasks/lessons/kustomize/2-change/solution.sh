D=/opt/course/lesson-kustomize/overlays/prod
new={{.IMG_NGINX}}
sed -i 's/replicas: 3/replicas: 4/' $D/replicas.yaml
sed -i "s/newTag: .*/newTag: \"${new##*:}\"/" $D/kustomization.yaml
k kustomize $D | grep -E 'replicas|image:'
k apply -k $D
k -n lesson-kz rollout status deploy api --timeout=90s
