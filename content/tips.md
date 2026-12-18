# Exam tips

Small habits that help you find the answer quickly. You don't need to memorise much.

## Every question
- Do what the line at the top of the question says **first**. In this app's mock exams that's `kubectl config use-context cka`. In the real exam it's an `ssh …` command, because each question is solved on its own host.
- In the real exam, `exit` back to the main terminal when you finish a question. You can't `ssh` from one question's host to the next.
- Read the whole question before typing. Note every name, Namespace, port and file path. Copying them from the question avoids typos.
- If a question takes more than about 6 minutes, flag it and move on. Every question is worth about the same.
- After `sudo -i` you need to `exit` **twice** to leave the host. Working on the wrong host is a common way to lose points.

## Let kubectl write the YAML
- `k run`, `k create deploy|svc|cm|secret|role|rolebinding|quota|priorityclass|ingress|cronjob|job` with `--dry-run=client -o yaml` gives you a starting file: `k create deploy x --image=nginx --dry-run=client -o yaml > x.yaml`.
- `$do` is a shortcut for those flags in **this lab only**. The exam gives you `k` and tab completion, but anything you define yourself is gone on the next question's host. Get used to typing the flags.
- **`k create <thing> -h`** has examples for almost everything. It's often quicker than the docs.
- `k explain <kind>.<field> --recursive | less` shows every field and how it nests. Required fields are marked `-required-`.
- Kinds with no `create` command, like DaemonSet, PV, PVC and LimitRange: generate something close (a Deployment for a DaemonSet), or copy from the docs.
- To change a live object: `k edit`, or `k get … -o yaml > f.yaml`, then edit and `k apply -f f.yaml`. If `edit` refuses a change, it saves a copy in `/tmp`, and `k replace --force -f` applies it.

## Find it, don't remember it
| You need | Look here |
|---|---|
| Static Pod manifests | `/etc/kubernetes/manifests/` (set by `staticPodPath` in `/var/lib/kubelet/config.yaml`) |
| Kubelet config and flags | `/var/lib/kubelet/config.yaml`, `/var/lib/kubelet/kubeadm-flags.env`, `systemctl cat kubelet` |
| Certs, keys, CA | `/etc/kubernetes/pki/` (etcd's are in `pki/etcd/`). Their paths are in each component's manifest. |
| etcd endpoints, certs, data dir | `grep -E 'file\|data-dir\|client-urls' /etc/kubernetes/manifests/etcd.yaml` |
| How the cluster was built | `k -n kube-system get cm kubeadm-config -o yaml` |
| Pod and Service CIDRs | `--cluster-cidr` in the controller-manager manifest, `--service-cluster-ip-range` in the apiserver's |
| CNI | `/etc/cni/net.d/`, `/opt/cni/bin/` |
| Resource short names and API groups | `k api-resources` (e.g. `--api-group=apps`) |
| Container runtime | `crictl ps`, `crictl logs`, `crictl inspect`, `crictl version` |

## Troubleshooting order
1. `k get nodes` and `k get pods -A | grep -v Running`. Find what's broken first.
2. `k describe <thing>`: read the **Events** at the bottom.
3. `k logs <pod>` (add `-p` for the previous container, `-c` to pick a container).
4. With the API down: `crictl ps -a`, `crictl logs <id>`, `journalctl -u kubelet -n 50`, `/var/log/pods/`.
5. Services: selector → `k get endpointslices` → `targetPort` → readiness → NetworkPolicy.
6. Pending Pods: no events means the scheduler is down. *0/N nodes available* means taints, resources or affinity.

## Check your work
- RBAC: `k auth can-i <verb> <resource> --as <user> -n <ns>`, or `--list`.
- Networking: `k run t --rm -it --image=busybox:1.37 --restart=Never -- wget -qO- -T2 http://svc.ns`.
- DNS: the same, with `nslookup <name>`.
- Rollouts: `k rollout status deploy/<name>`.

## Docs search terms that go straight to the right page
`kubeadm upgrade` · `etcd backup` (Operating etcd clusters) · `Certificate Signing Requests` ·
`Network Policies` · `PersistentVolume` (Configure a Pod to Use a PersistentVolume) ·
`Default memory requests` (LimitRange) · `Sidecar Containers` · `Node affinity` ·
`Taints and Tolerations` · `Ingress` · `Gateway API` · `Horizontal Pod Autoscaling` ·
`Container Runtimes` (node prerequisites) · `High Availability kubeadm` ·
`Kustomize` · `kubectl Quick Reference` (aliases, jsonpath, sort-by)

## Output tricks
- `-o jsonpath='{.items[*].metadata.name}'` and `-o custom-columns=NAME:.metadata.name,IP:.status.podIP`.
- `--sort-by=.metadata.creationTimestamp` works on any list.
- `--no-headers` and `-o name` give you clean lines to write into a file.
- `k get … -o yaml | grep -A5 <field>` is often quicker than writing the exact jsonpath.

## Vim
- Before pasting YAML, run `:set paste`. Afterwards run `:set nopaste`.
- Indent a block: select it with `V`, then press `>` or `<`.
- Delete to the end of the file: `dG`. Undo: `u`.
