k apply -f {{.dir}}/crd.yaml
k wait crd databases.ops.cka.io --for=condition=Established --timeout=60s
cat <<YAML | k apply -f -
apiVersion: ops.cka.io/v1alpha1
kind: Database
metadata: {name: orders, namespace: m1-crd}
spec: {engine: postgres, size: 10Gi}
YAML
k get crd | grep -c crd.projectcalico.org > {{.dir}}/calico-crd-count
k api-resources | grep databases          # SHORTNAMES column
echo db > {{.dir}}/shortname
