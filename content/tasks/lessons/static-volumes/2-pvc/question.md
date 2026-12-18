1. Create PVC `pvc-logs` in Namespace `lesson-pv` that requests `500Mi`, `ReadWriteOnce`, with
   storageClassName `manual`.
2. Write the capacity the bound claim actually got to `{{.dir}}/capacity`.
