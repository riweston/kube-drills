on $W1 "grep -l 'tier: static' /etc/kubernetes/manifests/* 2>/dev/null | xargs -r rm -f"
k delete svc {{.name}}-svc --ignore-not-found >/dev/null
