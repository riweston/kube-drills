#!/usr/bin/env bash
# post.sh — runs as root in every VM once all node IPs are known.
# /etc/hosts entries for cka-cp/cka-w1/cka-w2 and passwordless ssh (root + lima user).
set -euxo pipefail
LUSER=${SUDO_USER:?run via sudo}
LHOME=$(getent passwd "$LUSER" | cut -d: -f6)

install -m 644 /opt/cka/.state/hosts /etc/cka-hosts

# Re-applied on every boot in case cloud-init rewrites /etc/hosts.
cat >/usr/local/sbin/cka-hosts <<'EOF'
#!/bin/sh
sed -i '/# cka-lab$/d' /etc/hosts
while read -r ip name; do [ -n "$ip" ] && echo "$ip $name # cka-lab" >>/etc/hosts; done </etc/cka-hosts
EOF
chmod +x /usr/local/sbin/cka-hosts
cat >/etc/systemd/system/cka-hosts.service <<'EOF'
[Unit]
Description=cka-lab /etc/hosts entries
After=cloud-init.target network-online.target
[Service]
Type=oneshot
ExecStart=/usr/local/sbin/cka-hosts
[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable --now cka-hosts.service

for home_user in "root:/root" "$LUSER:$LHOME"; do
  u=${home_user%%:*} h=${home_user#*:}
  install -d -m 700 -o "$u" "$h/.ssh"
  install -m 600 -o "$u" /opt/cka/.state/ssh/id_ed25519 "$h/.ssh/id_ed25519"
  install -m 644 -o "$u" /opt/cka/.state/ssh/id_ed25519.pub "$h/.ssh/id_ed25519.pub"
  touch "$h/.ssh/authorized_keys"; chown "$u" "$h/.ssh/authorized_keys"; chmod 600 "$h/.ssh/authorized_keys"
  grep -q cka-lab "$h/.ssh/authorized_keys" || cat /opt/cka/.state/ssh/id_ed25519.pub >>"$h/.ssh/authorized_keys"
  cat >"$h/.ssh/config" <<'EOF'
Host cka-cp cka-w1 cka-w2
  StrictHostKeyChecking no
  UserKnownHostsFile /dev/null
  LogLevel ERROR
EOF
  chown "$u" "$h/.ssh/config"
done
echo "post done"
