k apply -f - <<'YAML'
apiVersion: drill.cka.io/v1
kind: Note
metadata: {name: first, namespace: lesson-ext}
spec: {text: hello, priority: 3}
YAML
k -n lesson-ext get notes
