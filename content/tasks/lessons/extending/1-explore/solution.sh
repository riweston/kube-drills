k api-resources | grep -i note
k get crd notes.drill.cka.io -o jsonpath='{.spec.group}/{.spec.versions[0].name}' > {{.dir}}/apiversion
k get crd notes.drill.cka.io -o jsonpath='{.spec.scope}' > {{.dir}}/scope
k explain note.spec
printf 'text\npriority\n' > {{.dir}}/required
