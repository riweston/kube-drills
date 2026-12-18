- `k -n lesson-config edit cm app-config` changes it in place.
- Environment variables are read once, when the container starts. They only change when the Pod is replaced
  (`k rollout restart deploy app`).
- Mounted ConfigMap files are updated by the kubelet on its next sync, usually within a minute.
  (Not if the volume uses `subPath`.)
