- Find the folder the kubelet watches: on `cka-w1`, `sudo grep staticPodPath /var/lib/kubelet/config.yaml`.
- Generate the manifest with `k run web-static --image=... $do > web-static.yaml`, copy it to `cka-w1`
  and put it in that folder (it needs `sudo`).
- The API shows a read-only *mirror* Pod named `<name>-<node>`.
