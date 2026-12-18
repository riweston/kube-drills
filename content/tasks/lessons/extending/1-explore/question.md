A CustomResourceDefinition (CRD) adds a new kind to the API. Operators use them to let you describe
things Kubernetes doesn't know about. One has just been installed: it adds the kind `Note`.

1. Write the `apiVersion` you'd use for a Note to `{{.dir}}/apiversion`, e.g. `apps/v1`.
2. Write whether Notes are `Namespaced` or `Cluster` scoped to `{{.dir}}/scope`.
3. Write the **required** fields of `Note.spec` to `{{.dir}}/required`, one per line.
