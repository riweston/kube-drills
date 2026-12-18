k -n lesson-rbac create sa ci-bot
k -n lesson-rbac create role ci-bot-role --verb=get,list,watch --resource=pods
k -n lesson-rbac create rolebinding ci-bot-rb --role=ci-bot-role --serviceaccount=lesson-rbac:ci-bot
k auth can-i list pods -n lesson-rbac --as system:serviceaccount:lesson-rbac:ci-bot
