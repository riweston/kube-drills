k -n wu-rbac create sa reader
k -n wu-rbac create role pod-reader --verb=get,list,watch --resource=pods
k -n wu-rbac create rolebinding reader-binding --role=pod-reader --serviceaccount=wu-rbac:reader
k auth can-i list pods -n wu-rbac --as system:serviceaccount:wu-rbac:reader
