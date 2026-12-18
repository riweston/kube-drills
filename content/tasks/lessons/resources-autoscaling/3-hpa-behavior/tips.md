- There's no flag for it in `k autoscale`. Edit the HPA: `k -n lesson-resources edit hpa api`.
- The field is `spec.behavior.scaleDown.stabilizationWindowSeconds`:
  `k explain hpa.spec.behavior.scaleDown`
