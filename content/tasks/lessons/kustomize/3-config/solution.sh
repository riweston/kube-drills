D=/opt/course/lesson-kustomize/overlays/prod
sed -i 's/LOG_LEVEL=info/LOG_LEVEL=debug/' $D/kustomization.yaml
k apply -k $D
k -n lesson-kz rollout status deploy api --timeout=90s
k -n lesson-kz get cm
