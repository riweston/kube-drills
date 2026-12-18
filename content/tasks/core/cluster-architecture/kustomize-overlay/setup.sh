mkdir -p {{.dir}}/base {{.dir}}/overlays/prod
cat >{{.dir}}/base/deployment.yaml <<YAML
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
spec:
  replicas: 1
  selector:
    matchLabels: {app: api}
  template:
    metadata:
      labels: {app: api}
    spec:
      terminationGracePeriodSeconds: 1
      containers:
      - name: api
        image: {{.IMG_NGINX_OLD}}
        envFrom:
        - configMapRef: {name: api-config}
YAML
cat >{{.dir}}/base/service.yaml <<'YAML'
apiVersion: v1
kind: Service
metadata:
  name: api
spec:
  selector: {app: api}
  ports:
  - port: 80
YAML
printf 'resources:\n- deployment.yaml\n- service.yaml\n' >{{.dir}}/base/kustomization.yaml
cat >{{.dir}}/overlays/prod/replicas.yaml <<'YAML'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
spec:
  replicas: 3
YAML
cat >{{.dir}}/overlays/prod/kustomization.yaml <<'YAML'
resources:
- ../base
patches:
- path: replicas.yaml
configMapGenerator:
- name: api-config
  literals:
  - LOG_LEVEL=debug
YAML
chmod -R a+rwX {{.dir}}
