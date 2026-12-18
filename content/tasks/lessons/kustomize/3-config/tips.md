- The value is in the overlay's `configMapGenerator:` block.
- A new value gives the ConfigMap a new hash suffix, so the Deployment's Pod template changes and the
  Pods restart with it. Editing a plain ConfigMap wouldn't restart anything.
- The old `api-config-<hash>` stays behind. That's expected.
