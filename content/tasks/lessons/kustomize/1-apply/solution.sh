D=/opt/course/lesson-kustomize
cat $D/overlays/prod/kustomization.yaml
k kustomize $D/overlays/prod > $D/rendered.yaml
k apply -k $D/overlays/prod
k -n lesson-kz rollout status deploy api --timeout=90s
