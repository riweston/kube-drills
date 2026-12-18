AS=system:serviceaccount:lesson-access:reporter
k auth can-i --list -n lesson-access --as $AS
for v in get list watch create update delete; do
  k auth can-i $v secrets -n lesson-access --as $AS >/dev/null && echo $v || true
done > {{.dir}}/secret-verbs
k auth can-i list secrets -n default --as $AS > {{.dir}}/default-secrets || true
cat {{.dir}}/secret-verbs {{.dir}}/default-secrets
