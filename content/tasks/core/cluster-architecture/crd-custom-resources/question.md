Some CustomResourceDefinitions are installed in the cluster.

1. Write the names of all CRDs in API group `data.cka.io` to `{{.dir}}/crds`, one per line.
2. Find the **required** fields of `Backup.spec` with `kubectl explain`, and write them to
   `{{.dir}}/required`, one per line.
3. Create Backup `nightly` in Namespace `crd-a` with schedule `"0 2 * * *"`, retention `7`
   and target `"s3://bkp"`.
4. Write every Backup in every Namespace to `{{.dir}}/all-backups`, one `<namespace>/<name>` per line.
