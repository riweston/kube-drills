k -n lesson-rbac run bot --image={{.IMG_BUSYBOX}} --dry-run=client -o yaml -- sleep 1d \
  | sed 's/^spec:$/spec:\n  serviceAccountName: ci-bot/' | k apply -f -
k -n lesson-rbac wait pod bot --for=condition=Ready --timeout=60s
