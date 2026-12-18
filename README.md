# Kube Drills

Hands-on practice for the Certified Kubernetes Administrator (CKA) exam: a real
**kubeadm** cluster on three Lima VMs on your Mac, a **web UI** with the
question next to a live terminal, auto-graded **labs**, timed **mock exams**
with partial credit, and a history of how you score per curriculum domain.

This is an independent study project. It isn't affiliated with or endorsed by the
CNCF or The Linux Foundation. See [Trademarks](#trademarks).

```
cka-cp  (control plane, v1.35)   ← runs the engine; your exam terminal
cka-w1  (worker, v1.35, joined)
cka-w2  (worker, v1.34, NOT joined — for the "upgrade + join this node" tasks)
```

The cluster has Calico (VXLAN, NetworkPolicy enforced), metrics-server, local-path
(the default StorageClass) and the Gateway API CRDs. The nodes have helm,
etcdctl, crictl and vim.

## Setup

You need an Apple Silicon Mac, Go, and Lima. Colima's bundled `limactl` works
too, and `./cka` finds it automatically. The VMs talk to each other over Lima's
`user-v2` network and use about 7 GiB of RAM.

```bash
./cka env up        # VMs + cluster + engine, ≈10 min the first time
```
```bash
./cka ui            # http://localhost:7070
```

| | |
|---|---|
| `./cka env stop` / `start` / `status` | pause and resume the VMs (the cluster is kept) |
| `./cka env rebuild` | start again from a clean cluster |
| `./cka build` | rebuild the Go engine and redeploy it to `cka-cp` |
| `./cka shell` | plain terminal on `cka-cp` |

## Using it

**Web UI** (`http://localhost:7070`):
- **Path:** the home page. Ten chapters in learning order (workloads first,
  cluster admin and troubleshooting later), ending with the timed exams.
  **Lessons** (`content/tasks/lessons/`) build up one topic in small steps in a
  single attempt: each step changes what the step before left in the cluster,
  unlocks once the one before passes, and has a **Do this step for me** button
  that runs its solution so you're never stuck (those steps don't count as
  solved). Chapters not yet converted use short one-idea drills
  (`content/tasks/drills/`). Then a **Put it together** lab (`final: true` in
  the path) combines them, with no tips, so you do it from memory. The order
  lives in `content/path.yaml`; `cka lint` flags any lab or lesson left off it.
- **Labs:** pick any task, then use Check, Tips, Solution and Reset. Tips say
  where to look (commands, files, docs pages) without giving the answer.
- **Exams:** start a timed mock. Each question has flags and notes, and Grade
  exam scores the whole attempt with partial credit.
- **History:** your score per CKA domain across all attempts.
- **Exam tips:** one page of general habits, where things live on a node, and
  docs search terms (`content/tips.md`).

The terminal on the right is a tmux session on `cka-cp`, so it survives page
reloads. Click any `code` in a question to copy it.

**CLI** (on the Mac as `./cka …`, or inside `cka-cp` as `cka …`):

```
cka list                     tasks and exams
cka start netpol             start a lab (id, or any unique part of it)
cka check [n] · cka tips [n] · cka solution [n] · cka q [n]
cka exam mock1               timed exam;   cka grade   to score it;   cka end
```

Files you're asked to write go in `/opt/course/<task-id>/`. Reach the workers
with `ssh cka-w1` and `sudo -i`. The shell has the `k` alias and completion, like the
exam's, vim set to 2-space indents, and two shortcuts the exam doesn't have: `$do`
(`--dry-run=client -o yaml`) and `$now`.

## Layout

```
cka                 host CLI (bash 3.2): VMs, build/deploy, proxies everything else
config.env          versions, VM sizes, images
env/provision/      VM provisioning (kubeadm, Calico, addons, engine install)
engine/             Go engine: content loader, checks (client-go + jq), runner,
                    SQLite history, web UI (embedded) + terminal websocket, CLI
content/
  tasks/<pack>/<domain>/<task>/   one folder per task
  exams/<id>.yaml                 exams pick tasks by id
  lib/helpers.sh                  bash helpers for setup steps and solutions
  charts/                         local Helm charts used by the Helm tasks
```

## Writing a task

A task is a folder. Adding one means adding a folder; you don't change any code.

```
content/tasks/core/services-networking/netpol-allow-lists/
  task.yaml      metadata, variables, setup, checks
  question.md    Markdown, templated; follows content/STYLE.md
  solution.sh    executable reference solution, templated
  tips.md        optional: where to look, not the answer (labs only, never in exams)
  *.sh / *.yaml  anything setup steps refer to
```

```yaml
id: netpol-allow-lists
title: "NetworkPolicies: default deny + allow lists"
domain: services-networking        # cluster-architecture | workloads-scheduling |
weight: 7                          # services-networking | storage | troubleshooting
node: cka-cp                       # where to solve it
vars:                              # picked per attempt, so repeat attempts differ
  ns: {choices: [shop, payments, billing]}
setup:                             # each step: namespaces | apply | run | script
  - namespaces: ["{{.ns}}"]        # deleted again when the attempt ends
  - apply: pods.yaml
  - run: wait_ready {{.ns}} app
late_setup: []                     # exams: runs after every question's setup (e.g. break a node last)
exclusive: false                   # optional: see "Parallel runs" below
cleanup:                           # undo anything outside the namespaces
  - run: coredns_restore
checks:
  - name: deny-all selects every Pod
    resource: {kind: netpol, ns: "{{.ns}}", name: deny-all, expr: '(.spec.podSelector|length)==0'}
  - name: frontend → backend allowed
    probe: {ns: "{{.ns}}", labels: {app: frontend}, url: http://backend}
  - name: other → db blocked
    probe: {ns: "{{.ns}}-other", url: "http://db.{{.ns}}", expect: deny}
```

Templates can use `{{.var}}`, `{{.dir}}` (the task's `/opt/course/<id>`),
`{{.id}}`, and every key in `config.env` (`{{.IMG_NGINX}}`, `{{.K8S_VERSION}}`…).

**Check types.** Every check can also take `timeout: 60s`, which retries it
until it passes:

| type | passes when |
|---|---|
| `resource` | the object (or a list, via `selector`) exists and the jq `expr` is truthy; `absent: true` inverts it |
| `can-i` | a SubjectAccessReview for `as` gives `expect` (`yes` by default) |
| `probe` | a throwaway Pod with the given `labels` in `ns` can fetch `url` (`expect: deny` inverts it); `match` is a regex the body must match |
| `dns` | `name` resolves to `ip` from inside the cluster |
| `file` | a file on `cka-cp` `equals`, `matches` a regex, or has the same `lines` in any order |
| `exec` | a command on `node` exits 0, with optional `equals` / `matches` on its output |
| `script` | an escape hatch: bash with the helpers loaded; exit 0 passes |

**An exam** is a YAML file listing tasks. Weights should sum to 100.

```yaml
title: Mock exam 1
duration: 120m
pass: 66
questions:
  - {task: netpol-allow-lists, weight: 8}
  - {task: broken-kubelet}           # falls back to the task's own weight
```

**Check your work:**

```bash
./cka lint                     # schema, files, templates, exam weights
```
```bash
./cka selftest netpol          # setup → checks fail → solution.sh → checks pass → teardown
```
```bash
./cka selftest --all           # isolated tasks 4 at a time (-j N), then the rest one by one
```

The selftest proves the task can be solved and that its checks tell solved from
unsolved. Mark one-way tasks (like a control-plane upgrade) `selftest: false`.

**Parallel runs.** Tasks that only touch their own Namespaces run side by side,
both in `selftest` and when an exam sets itself up. Tasks that change shared
state (nodes, control-plane manifests, etcd, CoreDNS, the default StorageClass,
Helm repos, PriorityClasses) run one at a time afterwards. The engine works this
out from what a task does: a non-`cka-cp` node, `cleanup` or `late_setup` steps,
node `exec` checks, or helpers like `on $W1`, `coredns_restore` or `sc_default`
in its scripts. If it guesses wrong, set `exclusive: true` or `false`. The
selftest also stops if the API is unhealthy after a task, so one broken task
can't take down the rest of the run.

## Writing a lesson

A lesson is a folder with a `lesson.yaml` and one task folder per step:

```
content/tasks/lessons/config-maps-secrets/
  lesson.yaml          id, title, blurb, and sections: [{title, steps: [task ids]}]
                       (or a flat steps: list); each section ends in a checkpoint
  1-env-key/           a normal task folder (task.yaml, question.md, …)
  2-env-from/
```

Steps share one Namespace and build on each other, so they have no `vars`, and
only the first step's setup may create Namespaces (lint checks both). Every
step's setup runs, in order, when the lesson starts. `cka selftest <lesson-id>`
runs the steps the way you would: check (should fail), solution, check (should
pass), one after another. Put the lesson on the path with `{lesson: <id>}`.

## Content

34 labs across all five CKA domains, 22 lessons, and a 14-question mock exam
(`mock1`) whose questions are exam-only, so they don't appear under Labs.
For a gentler start there's `warmup` (8 one-idea questions, 30 minutes), then
the short `starter` exam. The labs include the newer curriculum
items: preparing a node for kubeadm, installing a cluster component with Helm,
preparing an HA control-plane join, and the CNI/CRI/CSI interfaces. Every task except the one-way control-plane
upgrade passes `./cka selftest`.

## Limits

- No Gateway or Ingress controller runs, so those tasks are graded on the
  resource spec, not on live traffic.
- The exam questions share one cluster, so a broken node or component can affect
  other questions until you fix it. Probe checks may run on the control plane, so
  grading still works while a worker is down.
- The UI listens on localhost only. Its terminal is a shell on `cka-cp` with
  sudo, which is fine for a local lab.

## Contributing

New tasks are welcome if they're your own work. Start from the public
[CNCF curriculum](https://github.com/cncf/curriculum) and the
[Kubernetes docs](https://kubernetes.io/docs/). Please don't send:

- anything you saw in, or remember from, a real certification exam
- questions from paid courses or exam simulators, including reworded ones

If something here looks like it came from either, open an issue so it can be removed.

## Licence

[MIT](LICENSE). The bundled terminal, xterm.js, is also MIT: see
[its licence](engine/internal/web/static/vendor/xterm-LICENSE).

## Trademarks

Kubernetes, Certified Kubernetes Administrator and CKA are trademarks of The Linux
Foundation. They're used here only to say what this project helps you practise for.
