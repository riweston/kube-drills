k -n lesson-pods get deploy site -o json | jq '
  .spec.template.spec as $s
  | ($s.containers[] | select(.name=="ticker") | . + {restartPolicy: "Always"}) as $t
  | .spec.template.spec.containers = [$s.containers[] | select(.name!="ticker")]
  | .spec.template.spec.initContainers = ($s.initContainers + [$t])
  | del(.metadata.resourceVersion, .status)' | k replace -f -
k -n lesson-pods rollout status deploy site
