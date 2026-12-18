K={{.dir}}/overlays/prod/kustomization.yaml
new={{.IMG_NGINX}}
sed -i 's#^- \.\./base$#- ../../base#' $K
cat >> $K <<YAML
namespace: {{.ns}}
images:
- name: ${new%%:*}
  newTag: "${new##*:}"
YAML
k kustomize {{.dir}}/overlays/prod
k apply -k {{.dir}}/overlays/prod
k -n {{.ns}} rollout status deploy api --timeout=90s
