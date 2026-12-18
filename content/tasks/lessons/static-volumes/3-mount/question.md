Create Deployment `log-writer` in `lesson-pv` (image `{{.IMG_BUSYBOX}}`) that mounts `pvc-logs` at
`/logs` and runs `sh -c 'while true; do date >> /logs/out.log; sleep 5; done'`.
