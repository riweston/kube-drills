- Start from `k -n lesson-dyn run writer --image=... $do -- sh -c '...' > writer.yaml`.
- Add `volumes: [{name: data, persistentVolumeClaim: {claimName: data}}]` to the Pod spec and a
  `volumeMounts` entry to the container.
- `k get pv` now shows a volume the provisioner made for you.
