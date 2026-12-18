- **One command, no YAML.** Every flag is in `k run -h`:
  `k -n wu-pods run web --image={{.IMG_NGINX}} --labels=tier=frontend --port=80`
- **Check:** `k -n wu-pods get pod web --show-labels`
