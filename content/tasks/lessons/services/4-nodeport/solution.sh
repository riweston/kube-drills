k -n lesson-svc expose deploy backend --name=backend-np --type=NodePort --port=80 --target-port=http
k -n lesson-svc patch svc backend-np -p '{"spec":{"ports":[{"port":80,"nodePort":30290}]}}'
