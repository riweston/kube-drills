cat > {{.dir}}/crd.yaml <<'EOF'
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata: {name: databases.ops.cka.io}
spec:
  group: ops.cka.io
  scope: Namespaced
  names: {plural: databases, singular: database, kind: Database, shortNames: [db]}
  versions:
  - name: v1alpha1
    served: true
    storage: true
    additionalPrinterColumns:
    - {name: Engine, type: string, jsonPath: .spec.engine}
    schema:
      openAPIV3Schema:
        type: object
        properties:
          spec:
            type: object
            required: [engine, size]
            properties:
              engine: {type: string, enum: [postgres, mysql]}
              size: {type: string}
EOF
chmod 644 {{.dir}}/crd.yaml
