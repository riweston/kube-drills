chart_repo_up
helm -n {{.ns}} install legacy "$CHART_DIR/webapp-0.1.0.tgz" --wait --timeout 120s >/dev/null
helm -n {{.ns}} upgrade legacy "$CHART_DIR/webapp-0.1.0.tgz" --set image.tag=does-not-exist >/dev/null
as_user "helm repo remove cka >/dev/null 2>&1 || true"
helm repo remove cka >/dev/null 2>&1 || true
