k get crd -o name | sed 's#.*/##' | grep 'data\.cka\.io$' > {{.dir}}/crds
k explain backup.spec | grep -E '^ +[a-z]+.*-required-' || true     # look for -required-
printf 'schedule\ntarget\n' > {{.dir}}/required
cat <<YAML | k apply -f -
apiVersion: data.cka.io/v1
kind: Backup
metadata: {name: nightly, namespace: crd-a}
spec: {schedule: "0 2 * * *", retention: 7, target: "s3://bkp"}
YAML
k get backups -A --no-headers -o custom-columns=NS:.metadata.namespace,NAME:.metadata.name | awk '{print $1"/"$2}' > {{.dir}}/all-backups
