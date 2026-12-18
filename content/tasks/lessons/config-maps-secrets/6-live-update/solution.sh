k -n lesson-config patch configmap app-config -p '{"data":{"APP_COLOR":"green"}}'
k -n lesson-config exec deploy/app -- printenv APP_COLOR > {{.dir}}/env     # still blue
for i in $(seq 60); do
  [ "$(k -n lesson-config exec deploy/app -- cat /etc/app/APP_COLOR)" = green ] && break; sleep 3
done
k -n lesson-config exec deploy/app -- cat /etc/app/APP_COLOR > {{.dir}}/file   # green
