#!/usr/bin/env bash
# etcd-tools.sh — runs as root on cka-cp. Installs etcdctl + etcdutl matching the
# cluster's etcd image (Ubuntu's etcd-client is 3.4, which cannot restore
# snapshots for etcd 3.6). Idempotent.
set -euo pipefail
m=/etc/kubernetes/manifests/etcd.yaml
tag=$(grep -oE 'registry.k8s.io/etcd:[0-9.]+' "$m" 2>/dev/null | head -1 | cut -d: -f2)
[ -n "$tag" ] || tag=$(kubeadm config images list 2>/dev/null | grep -oE 'etcd:[0-9.]+' | cut -d: -f2)
[ -n "$tag" ] || { echo "cannot determine etcd version"; exit 1; }
ver="v$tag"
if /usr/local/bin/etcdutl version 2>/dev/null | grep -q "etcdutl version: ${tag}$"; then
  echo "etcd tools $ver already installed"; exit 0
fi
case $(uname -m) in aarch64|arm64) arch=arm64;; *) arch=amd64;; esac
tmp=$(mktemp -d)
curl -fsSL "https://github.com/etcd-io/etcd/releases/download/${ver}/etcd-${ver}-linux-${arch}.tar.gz" | tar -xz -C "$tmp"
install -m 755 "$tmp/etcd-${ver}-linux-${arch}/etcdctl" "$tmp/etcd-${ver}-linux-${arch}/etcdutl" /usr/local/bin/
rm -rf "$tmp"
echo "installed etcdctl + etcdutl $ver"
