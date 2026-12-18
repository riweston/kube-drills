#!/usr/bin/env bash
# install-engine.sh <binary> — runs as root on cka-cp. Installs the Go engine
# (cka CLI + web UI service) and matching etcd tools.
set -euo pipefail
BIN=${1:?binary path}
LUSER=${SUDO_USER:-$(cat /var/lib/cka/user 2>/dev/null || echo root)}
mkdir -p /var/lib/cka
[ -s /var/lib/cka/user ] || echo "$LUSER" >/var/lib/cka/user

install -m 755 "$BIN" /usr/local/bin/cka
bash /opt/cka/env/provision/etcd-tools.sh

# the old bash runner (retired) — remove its wrappers if an older build left them
rm -f /usr/local/bin/cka-runner /usr/local/bin/cka-legacy /etc/sudoers.d/cka

# ./cka shell is a tmux session: quiet status bar matching the UI, mouse scrolling.
# (The web terminal is a plain shell held by cka serve; xterm.js does its scrollback.)
cat >/etc/tmux.conf <<'EOF'
set -g mouse on
set -g history-limit 20000
set -g escape-time 10
set -g default-terminal "tmux-256color"
set -g status-style "bg=#0e1014,fg=#7d8593"
set -g status-left "#[fg=#7b93ff] cka #[default]"
set -g status-left-length 20
set -g status-right "#[fg=#545b68]%H:%M "
set -g window-status-current-style "fg=#e7e9ee"
set -g window-status-format " #I:#W "
set -g window-status-current-format " #I:#W "
set -g pane-border-style "fg=#20252e"
set -g pane-active-border-style "fg=#7b93ff"
set -g message-style "bg=#20252e,fg=#e7e9ee"
set -g mode-style "bg=#2c3557,fg=#e7e9ee"
EOF
runuser -u "$LUSER" -- tmux source-file /etc/tmux.conf >/dev/null 2>&1 || true

cat >/etc/systemd/system/cka-web.service <<'EOF'
[Unit]
Description=Kube Drills engine (web UI + API on 127.0.0.1:7070)
After=network-online.target kubelet.service

[Service]
ExecStart=/usr/local/bin/cka serve
Restart=always
RestartSec=3
Environment=HOME=/root

[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable cka-web >/dev/null 2>&1
systemctl restart cka-web
for _ in $(seq 20); do curl -fs http://127.0.0.1:7070/api/library >/dev/null && break; sleep 0.5; done
curl -fs http://127.0.0.1:7070/api/library >/dev/null && echo "cka-web running" || { journalctl -u cka-web -n 20 --no-pager; exit 1; }
