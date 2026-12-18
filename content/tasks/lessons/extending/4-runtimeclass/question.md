The kubelet runs containers through a container runtime (CRI), and a runtime can offer several
**handlers**, such as plain `runc` or a sandboxed one like gVisor. A RuntimeClass lets a Pod choose.

1. Create RuntimeClass `lesson-runc` with the handler `runc`.
2. Create Pod `app` (image `{{.IMG_NGINX}}`) in `lesson-ext` that uses it.
