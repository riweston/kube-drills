- A volume has two halves: `volumes` in the Pod spec, and `volumeMounts` in each container that uses it.
- `emptyDir: {}` is created empty when the Pod starts and deleted with the Pod. Every container in the
  Pod can mount it.
