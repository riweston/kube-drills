- Folders under `/var/log/pods` are named `<namespace>_<pod>_<uid>`.
- `sudo crictl ps --name kube-scheduler`, then `sudo crictl logs <id>`. Add `-a` to `ps` to see
  exited containers too: that's where a crash loop's last words are.
- Component logs go to stderr: redirect with `2>&1`.
