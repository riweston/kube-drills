cat > /tmp/urgent.yaml <<'YAML'
apiVersion: drill.cka.io/v1
kind: Note
metadata: {name: urgent, namespace: lesson-ext}
spec: {text: call back, priority: 9}
YAML
k apply -f /tmp/urgent.yaml 2> {{.dir}}/error || true
cat {{.dir}}/error
sed -i 's/priority: 9}/priority: 5, pinned: true}/' /tmp/urgent.yaml
k apply -f /tmp/urgent.yaml
