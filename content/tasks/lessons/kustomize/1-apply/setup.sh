D=/opt/course/lesson-kustomize
rm -rf $D; mkdir -p $D/base $D/overlays/prod
old={{.IMG_NGINX_OLD}}
cat >$D/base/deployment.yaml <<YAML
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
        image: $old
        envFrom:
        - configMapRef: {name: api-config}
YAML
cat >$D/base/service.yaml <<'YAML'
apiVersion: v1
kind: Service
metadata:
  name: api
spec:
  selector: {app: api}
  ports:
  - port: 80
YAML
cat >$D/base/kustomization.yaml <<'YAML'
resources:
- deployment.yaml
- service.yaml
YAML
cat >$D/overlays/prod/replicas.yaml <<'YAML'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
spec:
  replicas: 3
YAML
cat >$D/overlays/prod/kustomization.yaml <<YAML
resources:
- ../../base
namespace: lesson-kz
labels:
- pairs: {env: prod}
patches:
- path: replicas.yaml
images:
- name: ${old%%:*}
  newTag: "${old##*:}"
configMapGenerator:
- name: api-config
  literals:
  - LOG_LEVEL=info
YAML
chmod -R a+rwX $D
