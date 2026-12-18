- `kubectl kustomize <dir>` prints what a kustomization builds. `kubectl apply -k <dir>` applies it.
- Read the overlay's `kustomization.yaml` first: `resources` pulls in the base, and every other key
  changes something on top of it.
- The ConfigMap comes out as `api-config-<hash>`. Kustomize rewrites the Deployment's reference to match.
