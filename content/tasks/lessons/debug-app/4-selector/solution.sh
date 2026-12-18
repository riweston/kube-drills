k -n lesson-debug get endpointslices -l kubernetes.io/service-name=shop
k -n lesson-debug get svc shop -o wide
k -n lesson-debug get pod --show-labels
k -n lesson-debug patch svc shop -p '{"spec":{"selector":{"app":"shop"}}}'
