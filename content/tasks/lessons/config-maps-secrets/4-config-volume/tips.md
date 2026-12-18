- Two parts: a `volumes` entry in the Pod spec (`configMap: {name: app-config}`), and a `volumeMounts`
  entry in the container that uses the volume's name.
- `readOnly: true` goes on the mount.
- `k explain deploy.spec.template.spec.volumes.configMap`
