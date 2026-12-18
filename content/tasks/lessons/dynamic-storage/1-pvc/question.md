You ask for storage with a PersistentVolumeClaim. A StorageClass then creates a volume for it.

1. Create PVC `data` in Namespace `lesson-dyn`: `100Mi`, `ReadWriteOnce`, **without** a `storageClassName`.
2. Write the StorageClass it was given to `{{.dir}}/class`.
3. Write its status to `{{.dir}}/status`.

It stays `Pending` for now. The next step shows why.
