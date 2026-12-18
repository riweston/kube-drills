# shellcheck shell=bash
# Helpers for task setup steps, script checks and solution.sh — sourced by the
# engine (as root on cka-cp). The engine also exports TASK_ID, D (the task's work
# dir) and every template variable as VAR_<name>.
# shellcheck source=../../config.env
source /opt/cka/config.env
export KUBECONFIG=/etc/kubernetes/admin.conf
COURSE=/opt/course
STATE=/var/lib/cka
CP=cka-cp W1=cka-w1 W2=cka-w2
CKA_USER=$(cat "$STATE/user" 2>/dev/null || echo root)
D=${D:-$COURSE/${TASK_ID:-scratch}}
do="--dry-run=client -o yaml"
now="--force --grace-period 0"

k() { kubectl "$@"; }
log() { printf '    \e[2m%s\e[0m\n' "$*" >&2; }

# Run a shell command string on a node (locally when it's cka-cp).
on() {
  local node=$1; shift
  if [[ $node == "$CP" ]]; then bash -c "$*"
  else ssh -o BatchMode=yes -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null \
           -o ConnectTimeout=5 -o LogLevel=ERROR "root@$node" "$*"; fi
}
as_user() { sudo -u "$CKA_USER" -H bash -lc "$*"; }

# ---------- setup helpers ------------------------------------------------------
fresh_ns() {
  local ns i
  for ns in "$@"; do
    k delete ns "$ns" --ignore-not-found --wait=false >/dev/null 2>&1 || true
    # wait for it to be really gone: deletion is slow when the cluster is busy
    for ((i=0; i<150; i++)); do k get ns "$ns" >/dev/null 2>&1 || break; sleep 2; done
    k create ns "$ns" >/dev/null
  done
}
kapply() { k apply -f - >/dev/null; }   # kapply <<EOF ... EOF
wait_deploy() { k -n "$1" rollout status "deploy/$2" --timeout="${3:-180s}" >/dev/null 2>&1; }
wait_ready()  { k -n "$1" wait pod -l "$2" --for=condition=Ready --timeout="${3:-180s}" >/dev/null 2>&1; }
wait_pod()    { k -n "$1" wait pod "$2" --for=condition=Ready --timeout="${3:-120s}" >/dev/null 2>&1; }
wait_node()   { k wait node "$1" --for=condition=Ready --timeout="${2:-300s}" >/dev/null 2>&1; }
wait_api() {
  local i; for ((i=0; i<90; i++)); do k get --raw=/readyz >/dev/null 2>&1 && return 0; sleep 2; done; return 1
}

etcd_ctl() {
  ETCDCTL_API=3 etcdctl --endpoints=https://127.0.0.1:2379 \
    --cacert=/etc/kubernetes/pki/etcd/ca.crt \
    --cert=/etc/kubernetes/pki/etcd/server.crt \
    --key=/etc/kubernetes/pki/etcd/server.key "$@"
}

cp_minor() { kubeadm version -o short | sed -E 's/^v([0-9]+\.[0-9]+).*/\1/'; }
kubelet_version() { k get node "$1" -o jsonpath='{.status.nodeInfo.kubeletVersion}' 2>/dev/null; }

# Install the latest patch of a minor on a node (downgrades allowed), like the
# repo-switch you do in an upgrade.
node_pkgs() {
  local node=$1 minor=$2
  on "$node" "set -e; export DEBIAN_FRONTEND=noninteractive NEEDRESTART_MODE=a
    sed -i -E 's#/v1\.[0-9]+/#/v$minor/#' /etc/apt/sources.list.d/kubernetes.list
    apt-get update -qq
    v=\$(apt-cache madison kubeadm | awk '{print \$3}' | grep '^$minor\.' | head -1)
    apt-mark unhold kubeadm kubelet kubectl >/dev/null
    apt-get install -y -qq --allow-downgrades --allow-change-held-packages kubeadm=\$v kubelet=\$v kubectl=\$v >/dev/null
    apt-mark hold kubeadm kubelet kubectl >/dev/null"
}

node_reset() {
  local node=$1
  k delete node "$node" --ignore-not-found --wait=false >/dev/null 2>&1 || true
  on "$node" "kubeadm reset -f >/dev/null 2>&1 || true
    systemctl stop kubelet || true
    rm -rf /etc/cni/net.d/* /etc/kubernetes/kubelet.conf /etc/kubernetes/bootstrap-kubelet.conf /etc/kubernetes/pki /var/lib/kubelet/config.yaml
    crictl rm -af >/dev/null 2>&1 || true" || true
}

# cka-w2 back to the outdated, unjoined state.
w2_reset_prev() {
  log "resetting $W2 to v$K8S_PREV (unjoined) — takes a minute"
  node_reset "$W2"
  node_pkgs "$W2" "$K8S_PREV"
}

join_node() {
  local node=$1 cmd
  cmd=$(kubeadm token create --print-join-command)
  on "$node" "$cmd" >/dev/null 2>&1
  wait_node "$node"
}

# Make sure cka-w2 is part of the cluster on the control-plane version.
w2_ensure_joined() {
  if k get node "$W2" >/dev/null 2>&1 && [[ $(kubelet_version "$W2") == v$(cp_minor).* ]]; then
    wait_node "$W2" 120s && return 0
  fi
  log "joining $W2 to the cluster first — takes a couple of minutes"
  node_reset "$W2"
  node_pkgs "$W2" "$(cp_minor)"
  join_node "$W2"
}

coredns_restore() {
  [[ -f $STATE/coredns-cm.json ]] || return 0
  k replace -f "$STATE/coredns-cm.json" >/dev/null 2>&1 || k apply -f "$STATE/coredns-cm.json" >/dev/null
  k -n kube-system rollout restart deploy/coredns >/dev/null
  k -n kube-system rollout status deploy/coredns --timeout=120s >/dev/null 2>&1
}

sc_default() { # make $1 the only default StorageClass
  local sc
  for sc in $(k get sc -o name); do
    k annotate "$sc" storageclass.kubernetes.io/is-default-class=false --overwrite >/dev/null
  done
  k annotate sc "$1" storageclass.kubernetes.io/is-default-class=true --overwrite >/dev/null
}

# Local Helm repo "cka" at http://localhost:8879 with webapp 0.1.0 and 0.2.0,
# and node-agent 1.0.0.
chart_repo_up() {
  local dir=$STATE/chartrepo
  if ! curl -fs http://localhost:8879/index.yaml 2>/dev/null | grep -q 'node-agent'; then
    rm -rf "$dir"; mkdir -p "$dir"
    helm package /opt/cka/content/charts/webapp --version 0.1.0 --app-version 1.26-alpine -d "$dir" >/dev/null
    helm package /opt/cka/content/charts/webapp --version 0.2.0 --app-version 1.27-alpine -d "$dir" >/dev/null
    helm package /opt/cka/content/charts/node-agent -d "$dir" >/dev/null
    helm repo index "$dir" --url http://localhost:8879 >/dev/null
    systemctl stop cka-chartrepo >/dev/null 2>&1 || true
    systemctl reset-failed cka-chartrepo >/dev/null 2>&1 || true
    systemd-run --unit=cka-chartrepo -p Restart=always python3 -m http.server 8879 --bind 127.0.0.1 --directory "$dir" >/dev/null 2>&1
    sleep 1
  fi
}
CHART_DIR=$STATE/chartrepo

# Back up a node file before a task breaks it; restore it in task_cleanup.
backup_file()  { on "$1" "mkdir -p /var/lib/cka-backup && cp -a '$2' '/var/lib/cka-backup/$TASK_ID-$(basename "$2")'"; }
restore_file() { on "$1" "f='/var/lib/cka-backup/$TASK_ID-$(basename "$2")'; [ -f \"\$f\" ] && cp -a \"\$f\" '$2' || true"; }

# ---------- probes (run a short-lived busybox pod) ------------------------------
_wait_done() {
  local ns=$1 p=$2 t=${3:-60} phase i
  for ((i=0; i<t; i++)); do
    phase=$(k -n "$ns" get pod "$p" -o jsonpath='{.status.phase}' 2>/dev/null)
    [[ $phase == Succeeded ]] && return 0
    [[ $phase == Failed ]] && return 1
    sleep 1
  done
  return 1
}
# run_in <ns> <labels> <shell cmd>  → prints pod output, returns its exit status
run_in() {
  local ns=$1 labels=$2 cmd=$3 p="cka-probe-$RANDOM$RANDOM" rc
  k -n "$ns" run "$p" --image="$IMG_BUSYBOX" --restart=Never --labels="$labels" \
    --command -- sh -c "$cmd" >/dev/null 2>&1 || return 1
  _wait_done "$ns" "$p" 60; rc=$?
  k -n "$ns" logs "$p" 2>/dev/null
  k -n "$ns" delete pod "$p" --now --wait=false >/dev/null 2>&1
  return $rc
}
probe()      { run_in "$1" "${3:-run=cka-probe}" "wget -qO- -T 3 $2" >/dev/null; }      # probe ns url [labels]
probe_fail() { ! probe "$@"; }
probe_grep() { run_in "$1" "${4:-run=cka-probe}" "wget -qO- -T 3 $2" | grep -Eq "$3"; } # ns url regex [labels]
resolve()    { run_in "${3:-default}" run=cka-probe "nslookup $1" | grep -A3 -E "^Name:" | grep -Eq "Address:? *$2"; } # name ip [ns]

# ---------- predicates (handy in script checks) ------------------------------------
# jqk <kubectl get args...> '<jq filter>'   → true if filter is truthy
jqk() {
  local filter=${*: -1}
  local args=("${@:1:$#-1}")
  k get "${args[@]}" -o json 2>/dev/null | jq -e "$filter" >/dev/null
}
file_has()  { [[ -s $1 ]] && grep -Eq "$2" "$1"; }   # file_has path regex
file_eq()   { [[ -s $1 ]] && [[ $(sed -e 's/[[:space:]]*$//' "$1" | sed '/^$/d') == "$2" ]]; }
can_i()     { [[ $(k auth can-i "$@" 2>/dev/null) == yes ]]; }   # can_i verb res -n ns --as x
cannot_i()  { [[ $(k auth can-i "$@" 2>/dev/null) == no ]]; }

# sweep_storage <task-id>...: delete files earlier attempts left on the nodes.
# The engine runs it before a setup, when no question is in progress. Keeps the
# work dirs of the given tasks, and any etcd data dir that is live or mounted.
# clear_workspace USER: run before each setup. Sweeps every task's storage,
# empties the terminal user's home of scratch files (dotfiles stay), and removes
# scratch YAML and kubectl-edit leftovers from /tmp on every node.
# Power off the workers, then cka-cp a few seconds later so the web request
# that asked for it can still answer. Start again with ./cka env start.
shutdown_cluster() {
  local n
  for n in "$W1" "$W2"; do on "$n" 'systemctl --no-block poweroff' || log "$n: not reachable"; done
  systemd-run --quiet --on-active=4 --unit="cka-poweroff-$$" systemctl poweroff
}

clear_workspace() {
  local u=$1 kind=${2:-} home n
  reset_cluster "$u"
  sweep_storage
  reset_context "$u" "$kind"
  if [[ -n $u && $u != root ]]; then
    home=$(getent passwd "$u" | cut -d: -f6)
    if [[ -d $home && $home == /home/* ]]; then
      find "$home" -mindepth 1 -maxdepth 1 ! -name '.*' -exec rm -rf {} +
    fi
  fi
  for n in "$CP" "$W1" "$W2"; do
    on "$n" "find /tmp -maxdepth 1 -type f \( -name '*.yaml' -o -name '*.yml' -o -name '*.json' -o -name 'kubectl-edit-*' \) -delete" >/dev/null 2>&1 || true
  done
}

# reset_context USER [KIND]: like the real exam, each exam question starts by
# switching context. The user's kubeconfig keeps the real context as `cka` and
# gets an empty `no-cluster` context (no credentials). Exams switch to it, so
# forgetting `kubectl config use-context cka` fails loudly; labs and lessons
# switch to `cka`, so there's nothing to do before starting.
reset_context() {
  local u=$1 kind=${2:-} home kc
  [[ -n $u && $u != root ]] || return 0
  home=$(getent passwd "$u" | cut -d: -f6); kc=$home/.kube/config
  [[ -f $kc ]] || return 0
  local K=(kubectl --kubeconfig "$kc" config)
  if ! "${K[@]}" get-contexts cka >/dev/null 2>&1; then
    if "${K[@]}" get-contexts kubernetes-admin@kubernetes >/dev/null 2>&1; then
      "${K[@]}" rename-context kubernetes-admin@kubernetes cka >/dev/null
    else
      "${K[@]}" set-context cka --cluster=kubernetes --user=kubernetes-admin >/dev/null
    fi
  fi
  # a dummy token: no credentials at all would make kubectl prompt for a username
  "${K[@]}" set-credentials nobody --token=no-cluster >/dev/null
  "${K[@]}" set-context no-cluster --cluster=kubernetes --user=nobody >/dev/null
  if [[ $kind == exam ]]; then
    "${K[@]}" use-context no-cluster >/dev/null
  else
    "${K[@]}" use-context cka >/dev/null
  fi
  chown "$u" "$kc"
}

# reset_cluster USER: put the cluster back to how ./cka env build left it, so
# nothing from an earlier lab (or from poking around) leaks into the next one.
# Task cleanup steps undo what setups did; this also catches what you created
# yourself. It keeps the add-ons the build installed and only removes the rest.
BASE_NS="default kube-system kube-public kube-node-lease local-path-storage"
BASE_CP_MANIFESTS="etcd.yaml kube-apiserver.yaml kube-controller-manager.yaml kube-scheduler.yaml"
reset_cluster() {
  local u=$1 n keep_ns name
  keep_ns=" $BASE_NS "
  _del() { [[ $# -gt 1 ]] && k delete "$@" --ignore-not-found --wait=false >/dev/null 2>&1 || true; }
  _names() { k get "$1" -o jsonpath='{range .items[*]}{.metadata.name}{"\n"}{end}' 2>/dev/null; }

  # Namespaces, and everything in them
  _del ns $(_names ns | while read -r name; do [[ $keep_ns == *" $name "* ]] || echo "$name"; done)
  # the default Namespace: keep only what Kubernetes puts there
  for name in deploy sts ds rs job cronjob pod pvc cm secret sa role rolebinding netpol ingress hpa pdb resourcequota limitrange; do
    k -n default get "$name" -o name 2>/dev/null | grep -vxE 'configmap/kube-root-ca.crt|serviceaccount/default' |
      xargs -r kubectl -n default delete --ignore-not-found --wait=false >/dev/null 2>&1 || true
  done
  k -n default get svc -o name 2>/dev/null | grep -vx service/kubernetes |
    xargs -r kubectl -n default delete --ignore-not-found --wait=false >/dev/null 2>&1 || true
  k -n default get gateway,httproute -o name 2>/dev/null |
    xargs -r kubectl -n default delete --ignore-not-found --wait=false >/dev/null 2>&1 || true

  # wait (up to a minute) for those Namespaces to go, so their PVCs release their PVs
  for n in $(seq 30); do
    _names ns | grep -qvxE "${BASE_NS// /|}" || break; sleep 2
  done

  # Storage: every PV not claimed from a kept Namespace, every StorageClass but
  # local-path, and local-path is the only default again
  k get pv -o json 2>/dev/null | jq -r --arg keep "$keep_ns" \
    '.items[] | select(.spec.claimRef.namespace as $n | $n == null or ($keep | contains(" " + $n + " ") | not)) | .metadata.name' |
    xargs -r kubectl delete pv --ignore-not-found --wait=false >/dev/null 2>&1 || true
  _del sc $(_names sc | grep -vx local-path)
  if k get sc local-path >/dev/null 2>&1; then
    k get sc -o name | grep -vx storageclass.storage.k8s.io/local-path |
      xargs -r -I{} kubectl annotate {} storageclass.kubernetes.io/is-default-class- >/dev/null 2>&1 || true
    k annotate sc local-path storageclass.kubernetes.io/is-default-class=true --overwrite >/dev/null 2>&1 || true
  fi

  # Other cluster-wide objects labs create
  _del priorityclass $(_names priorityclass | grep -v '^system-')
  _del runtimeclass $(_names runtimeclass)
  _del gatewayclass $(_names gatewayclass)
  _del ingressclass $(_names ingressclass | grep -vx nginx)
  _del crd $(_names crd | grep -vE '\.(projectcalico\.org|gateway\.networking\.k8s\.io|policy\.networking\.k8s\.io)$')
  _del clusterrole $(_names clusterrole | grep -vE '^(system:|kubeadm:|calico-|local-path-|metrics-server|admin$|edit$|view$|cluster-admin$)')
  _del clusterrolebinding $(_names clusterrolebinding | grep -vE '^(system:|kubeadm:|calico-|local-path-|metrics-server|cluster-admin$)')
  _del csr $(k get csr -o json 2>/dev/null | jq -r '.items[] | select(.spec.signerName | test("^kubernetes.io/kube(let-serving|-apiserver-client-kubelet)$") | not) | .metadata.name')

  # Nodes: schedulable, no extra labels, and only the control-plane taint on cka-cp
  for n in $(_names node); do
    k uncordon "$n" >/dev/null 2>&1 || true
    k get node "$n" -o json | jq -r '.metadata.labels | keys[] |
      select(test("^(beta\\.)?kubernetes\\.io/|^node-role\\.kubernetes\\.io/control-plane$|^node\\.kubernetes\\.io/exclude-from-external-load-balancers$") | not) | . + "-"' |
      xargs -r kubectl label node "$n" >/dev/null 2>&1 || true
    k get node "$n" -o json | jq -r '.spec.taints[]? | select(.key | startswith("node.kubernetes.io/") | not) |
      select(.key != "node-role.kubernetes.io/control-plane" or .effect != "NoSchedule") | .key + ":" + .effect + "-"' |
      xargs -r kubectl taint node "$n" >/dev/null 2>&1 || true
  done
  k taint node "$CP" node-role.kubernetes.io/control-plane:NoSchedule --overwrite >/dev/null 2>&1 || true

  # Static Pods you added (control-plane manifests stay), and Helm repos
  on "$CP" "cd /etc/kubernetes/manifests && for f in *; do [ -f \"\$f\" ] || continue
      case ' $BASE_CP_MANIFESTS ' in *\" \$f \"*) ;; *) rm -f \"\$f\";; esac; done" >/dev/null 2>&1 || true
  for n in "$W1" "$W2"; do on "$n" 'rm -f /etc/kubernetes/manifests/*' >/dev/null 2>&1 || true; done
  helm repo list -o json 2>/dev/null | jq -r '.[].name' | xargs -r -n1 helm repo remove >/dev/null 2>&1 || true
  [[ -n $u && $u != root ]] && as_user "helm repo list -o json 2>/dev/null | jq -r '.[].name' | xargs -r -n1 helm repo remove >/dev/null 2>&1" || true
  return 0
}

sweep_storage() {
  local keep=" $* " d live mounted
  for d in /opt/course/*/; do
    d=${d%/}; [[ -d $d && $keep != *" ${d##*/} "* ]] && rm -rf "$d"
  done

  # etcd data dirs from restore questions (/var/lib/etcd itself always stays)
  live=$(grep -B4 'name: etcd-data$' /etc/kubernetes/manifests/etcd.yaml 2>/dev/null | sed -nE 's/^[[:space:]]+path:[[:space:]]*//p' | head -1)
  mounted=$(crictl inspect $(crictl ps -q 2>/dev/null) 2>/dev/null | jq -r '.status.mounts[]?.hostPath' 2>/dev/null)
  if [[ -n $live ]]; then
    for d in /var/lib/etcd-*/; do
      d=${d%/}; [[ -d $d ]] || continue
      [[ $d == "$live" ]] && continue
      grep -qxF "$d" <<<"$mounted" && continue
      rm -rf "$d"
    done
  fi

  # on every node: hostPath volumes from storage questions (all of /srv), and local-path
  # volume dirs whose PersistentVolume no longer exists
  local pvs; pvs=$(k get pv -o jsonpath='{range .items[*]}{.metadata.name}{"\n"}{end}' 2>/dev/null) || return 0
  for n in "$CP" "$W1" "$W2"; do
    on "$n" "pvs='$pvs'; rm -rf /srv/* /Volumes/Data
      for d in /opt/local-path-provisioner/pvc-*; do
        [ -d \"\$d\" ] || continue
        b=\${d##*/}; grep -qx \"\${b%%_*}\" <<<\"\$pvs\" || rm -rf \"\$d\"
      done" >/dev/null 2>&1 || true
  done
}
