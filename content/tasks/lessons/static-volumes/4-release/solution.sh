k -n lesson-pv delete deploy log-writer
k -n lesson-pv delete pvc pvc-logs
sleep 3
k get pv pv-logs -o jsonpath='{.status.phase}' > {{.dir}}/status
