k -n lesson-ds create deploy log-agent --image={{.IMG_BUSYBOX}} --dry-run=client -o yaml -- sleep infinity \
  | sed -e 's/^kind: Deployment/kind: DaemonSet/' -e '/replicas:/d' -e '/strategy:/d' -e '/status:/d' \
  | k apply -f -
k -n lesson-ds rollout status ds log-agent
