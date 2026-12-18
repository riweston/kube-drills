- `k apply -f note.yaml 2> error` saves the error message.
- `k explain note.spec.priority` shows the description; `k get crd notes.drill.cka.io -o yaml` shows the
  `minimum` and `maximum` behind it.
