k -n {{.ns}} get pod                      # 0/1 READY → readiness probe
k -n {{.ns}} describe pod -l app=api | grep -i readiness || true   # HTTP 404 on /healthz
k -n {{.ns}} patch deploy api --type=json -p '[{"op":"replace","path":"/spec/template/spec/containers/0/readinessProbe/httpGet/path","value":"/"}]'
k -n {{.ns}} get endpointslices -l kubernetes.io/service-name=api   # no endpoints → selector typo
k -n {{.ns}} patch svc api --type=merge -p '{"spec":{"selector":{"app":"api"},"ports":[{"port":80,"targetPort":80}]}}'
k -n {{.ns}} rollout status deploy api
