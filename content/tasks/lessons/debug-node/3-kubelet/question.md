A node goes `NotReady` when its kubelet stops reporting. You'll cause it, then fix it the way you
would in the exam.

1. Disable and stop the kubelet on `cka-w1` with `sudo systemctl disable --now kubelet`.
2. Write the STATUS `kubectl get node cka-w1` shows after about 40 seconds to `{{.dir}}/status`.
3. Fix `cka-w1` so it's `Ready` again, and stays so after a reboot.

`ticker` keeps running the whole time: containers don't need the kubelet once started.
