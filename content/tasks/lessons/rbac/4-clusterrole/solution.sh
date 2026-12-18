k create clusterrole node-reader --verb=get,list,watch --resource=nodes
k create clusterrolebinding ci-bot-nodes --clusterrole=node-reader --serviceaccount=lesson-rbac:ci-bot
k auth can-i list nodes --as system:serviceaccount:lesson-rbac:ci-bot
