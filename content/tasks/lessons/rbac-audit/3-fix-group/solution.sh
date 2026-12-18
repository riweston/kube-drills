k api-resources | grep -w pods
k -n lesson-access patch role cleaner --type=json -p '[{"op":"replace","path":"/rules/0/apiGroups","value":[""]}]'
k auth can-i delete pods -n lesson-access --as system:serviceaccount:lesson-access:cleaner
