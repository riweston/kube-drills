k -n lesson-rbac-staging create rolebinding ci-bot-view --clusterrole=view --serviceaccount=lesson-rbac:ci-bot
k auth can-i list deploy -n lesson-rbac-staging --as system:serviceaccount:lesson-rbac:ci-bot
